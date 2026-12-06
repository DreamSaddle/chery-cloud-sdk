<?php
declare(strict_types=1);
namespace CheryVehicleSDK;
final class Crypto {
    public static function json(mixed $value): string {
        return json_encode($value, JSON_THROW_ON_ERROR | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES | JSON_PRESERVE_ZERO_FRACTION);
    }
    public static function aes(string $text, string $key, string $iv): string {
        if (!in_array(strlen($key), [16,24,32], true) || strlen($iv) !== 16) { throw new ProtocolException('Invalid AES key or IV length'); }
        $out = openssl_encrypt($text, 'aes-' . (strlen($key)*8) . '-cbc', $key, OPENSSL_RAW_DATA, $iv);
        if ($out === false) { throw new ProtocolException('AES encryption failed'); }
        return $out;
    }
    public static function appEncrypt(string $text, string $key, ?string $iv = null): string {
        $iv ??= random_bytes(16);
        return str_replace('+', '-', base64_encode($iv . self::aes($text, $key, $iv)));
    }
    public static function loginPassword(string $password, string $random, string $iv): string {
        return base64_encode(self::aes($password . '|' . $random, $random, $iv));
    }
    private static function primitive(mixed $value): string { return is_string($value) ? $value : self::json($value); }
    public static function canonical(array|\stdClass $body): string {
        $body = (array)$body; ksort($body, SORT_STRING); $out = '';
        foreach ($body as $key => $value) {
            $out .= $key . '=';
            if ($value instanceof \stdClass || (is_array($value) && !array_is_list($value))) {
                $out .= self::canonical($value);
            } elseif (is_array($value)) {
                foreach ($value as $entry) {
                    if ($entry instanceof \stdClass || (is_array($entry) && !array_is_list($entry))) {
                        $out .= self::canonical($entry);
                        if (str_ends_with($out, '&')) { $out = substr($out, 0, -1); }
                    } elseif (is_array($entry)) { throw new ProtocolException('Nested arrays unsupported'); }
                    else { $out .= self::primitive($entry); }
                }
            } else { $out .= self::primitive($value); }
            $out .= '&';
        }
        return $out;
    }
    public static function sign(array $body, string $secret, string $nonce, string $timestamp, string $brand = 'chery'): string {
        $input = self::canonical($body) . 'secretKey=' . $secret . '&nonce=' . $nonce . '&timestamp=' . $timestamp . '&x-App-Id=' . $brand;
        return strtoupper(base64_encode(hash_hmac('sha256', $input, $secret, true)));
    }
    public static function nonce(): string {
        $alphabet = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789'; $out = '';
        for ($i=0; $i<32; $i++) { $out .= $alphabet[random_int(0,61)]; }
        return $out;
    }
}
