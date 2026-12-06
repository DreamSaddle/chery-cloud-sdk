<?php
declare(strict_types=1);
namespace CheryVehicleSDK;
/** QQ login wire helpers; no account credentials or network state. */
final class QQ {
    public static function safe(string $value): bool { return preg_match('/\S/u',$value)===1 && preg_match('/\p{Cc}/u',$value)===0; }
    public static function phone(string $phone): void { if (!preg_match('/^[0-9]{11}$/D',$phone)) { throw new SdkException('Expected an 11-digit mobile number'); } }
    public static function encrypt(string $value): string { return $value===''?'':base64_encode(Crypto::aes($value,base64_decode('nikj4liDc4IWcEpxphgq6A==',true),base64_decode('vnSIJRf1/meurpKBZZcddA==',true))); }
    public static function sign(array $body,string $device,string $timestamp,string $nonce): string {
        $params=$body+['device-id'=>$device,'timestamp'=>$timestamp,'nonce'=>$nonce];ksort($params,SORT_STRING);$parts=[];
        foreach ($params as $key=>$value) { $parts[]=$key.'='.(string)$value; }
        return strtoupper(md5(implode('&',$parts).'&key=2ae4aaf29c920987e3b8a82a635e3cf96b4bf9115fd510fc8439735d66a5ed40'));
    }
}
