<?php
declare(strict_types=1);
namespace CheryVehicleSDK;
interface Transport {
    /** Return ['status'=>int,'body'=>string]; no redirects or automatic POST retries. */
    public function request(string $method,string $url,array $headers,?string $body,float $timeout): array;
}
final class CurlTransport implements Transport {
    public function request(string $method,string $url,array $headers,?string $body,float $timeout): array {
        $c=curl_init($url); if ($c===false) { throw new TransportException('Cannot initialize HTTP'); }
        $headerLines=[];foreach ($headers as $k=>$v) { $headerLines[]=$k.': '.$v; }
        $options=[CURLOPT_CUSTOMREQUEST=>$method,CURLOPT_RETURNTRANSFER=>true,CURLOPT_FOLLOWLOCATION=>false,
            CURLOPT_SSL_VERIFYPEER=>true,CURLOPT_SSL_VERIFYHOST=>2,CURLOPT_HTTPHEADER=>$headerLines,
            CURLOPT_TIMEOUT_MS=>max(1,(int)ceil($timeout*1000)),CURLOPT_CONNECTTIMEOUT_MS=>max(1,min(10000,(int)ceil($timeout*1000))),
            CURLOPT_PROXY=>'', CURLOPT_PROTOCOLS=>CURLPROTO_HTTPS];
        if ($body!==null) { $options[CURLOPT_POSTFIELDS]=$body; }
        curl_setopt_array($c,$options);
        try {
            $raw=curl_exec($c); $errno=curl_errno($c); $status=(int)curl_getinfo($c,CURLINFO_HTTP_CODE);
            if ($raw===false) { throw new TransportException('Network request failed (curl '.$errno.')'); }
            if (strlen($raw)>8*1024*1024) { throw new ProtocolException('Response too large'); }
            return ['status'=>$status,'body'=>$raw];
        } finally { curl_close($c); }
    }
}
