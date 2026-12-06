<?php
declare(strict_types=1);
namespace CheryVehicleSDK;
interface SessionStore {
    public function load(): ?array;
    public function save(array $session): void;
    public function clear(): void;
}
final class SessionFormat {
    public static function clean(array $s): array {
        $allowedApp=array_flip(['accessToken','refreshToken','expireAt','refreshExpireAt']);
        $allowedSdk=array_flip(['sdk_token','sdk_token_expire','sdk_refresh_token','sdk_refresh_token_expire','userId','dtspUserId','stspUserId','appSecret']);
        return ['version'=>1,'phone'=>(string)($s['phone']??''),'device_id'=>(string)($s['device_id']??''),
            'app'=>(object)array_intersect_key((array)($s['app']??[]),$allowedApp),
            'sdk'=>(object)array_intersect_key((array)($s['sdk']??[]),$allowedSdk)];
    }
    public static function copy(array $s): array { return json_decode(Crypto::json(self::clean($s)),true,512,JSON_THROW_ON_ERROR); }
}
final class MemoryStore implements SessionStore {
    private ?array $session = null;
    public function load(): ?array { return $this->session === null ? null : SessionFormat::copy($this->session); }
    public function save(array $session): void { $this->session = SessionFormat::copy($session); }
    public function clear(): void { $this->session = null; }
    public function __debugInfo(): array { return ['session'=>'[redacted]']; }
}
final class EncryptedFileStore implements SessionStore {
    private const MAGIC = "CHERYG1\0";
    public function __construct(private string $path, private string $key) {
        if (strlen($key)!==32) { throw new SdkException('Session key must be exactly 32 bytes'); }
    }
    public function __debugInfo(): array { return ['store'=>'[redacted]']; }
    public static function generateKey(): string { return random_bytes(32); }
    public function load(): ?array {
        if (!is_file($this->path)) { return null; }
        $raw=@file_get_contents($this->path);
        if ($raw===false || strlen($raw)<36 || !str_starts_with($raw,self::MAGIC)) { throw new SdkException('Invalid session file'); }
        $iv=substr($raw,8,12); $sealed=substr($raw,20); $tag=substr($sealed,-16); $cipher=substr($sealed,0,-16);
        $plain=openssl_decrypt($cipher,'aes-256-gcm',$this->key,OPENSSL_RAW_DATA,$iv,$tag,self::MAGIC);
        if ($plain===false) { throw new SdkException('Wrong session key or modified cache'); }
        try { $value=json_decode($plain,true,512,JSON_THROW_ON_ERROR); }
        catch (\JsonException) { throw new SdkException('Invalid session format'); }
        if (!is_array($value) || ($value['version']??null)!==1) { throw new SdkException('Unsupported session format'); }
        return $value;
    }
    public function save(array $session): void {
        $plain=Crypto::json(SessionFormat::clean($session)); $iv=random_bytes(12); $tag='';
        $cipher=openssl_encrypt($plain,'aes-256-gcm',$this->key,OPENSSL_RAW_DATA,$iv,$tag,self::MAGIC,16);
        if ($cipher===false) { throw new SdkException('Session encryption failed'); }
        $dir=dirname($this->path);
        if (!is_dir($dir) && !@mkdir($dir,0700,true) && !is_dir($dir)) { throw new SdkException('Cannot create session directory'); }
        $temp=tempnam($dir,'.chery-session-');
        if ($temp===false) { throw new SdkException('Cannot create session file'); }
        try {
            if (!chmod($temp,0600)) { throw new SdkException('Cannot restrict session file permissions'); }
            if (file_put_contents($temp,self::MAGIC.$iv.$cipher.$tag,LOCK_EX)===false || !@rename($temp,$this->path)) { throw new SdkException('Cannot save session file'); }
        } finally { if (is_file($temp)) { @unlink($temp); } }
    }
    public function clear(): void { if (is_file($this->path) && !@unlink($this->path)) { throw new SdkException('Cannot clear session file'); } }
}
