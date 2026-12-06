<?php
declare(strict_types=1);
namespace CheryVehicleSDK;
/** Explicit private HTTPS helper; no phone or app credentials are sent to it. */
final class CaptchaSolver {
 private string $endpoint;private Transport $transport;
 public function __construct(string $baseURL,private string $token,?Transport $transport=null){
  $u=parse_url($baseURL);if(!$u||($u['scheme']??'')!=='https'||empty($u['host'])||isset($u['user'])||isset($u['pass'])||isset($u['query'])||isset($u['fragment'])||preg_match('/\s/',$baseURL)||!preg_match('/^[\x21-\x7e]+$/D',$token)){throw new SdkException('Invalid CAPTCHA helper settings');}
  $this->endpoint=rtrim($baseURL,'/').'/v1/captcha/solve';$this->transport=$transport??new CurlTransport();
 }
 public function __debugInfo():array{return ['mode'=>'private-helper'];}
 public function solve(string $phone):CaptchaTicket {
  if(!preg_match('/^[0-9]{11}$/D',$phone)){throw new SdkException('Invalid phone');}$start=hrtime(true)/1e9;
  $r=$this->transport->request('POST',$this->endpoint,['Authorization'=>'Bearer '.$this->token,'Content-Type'=>'application/json'],'{}',30);
  if($r['status']!==200||strlen($r['body'])>65536){throw new ProtocolException('CAPTCHA helper rejected request');}
  try{$v=json_decode($r['body'],true,512,JSON_THROW_ON_ERROR);}catch(\Throwable){throw new ProtocolException('Invalid CAPTCHA helper response');}
  if(!is_array($v)||($v['status']??null)!==200){throw new ProtocolException('Invalid CAPTCHA helper response');}
  return new CaptchaTicket($phone,$v['data']??null,$start);
 }
}
final class CaptchaTicket {
 private ?array $proof;private float $deadline;
 public function __construct(private string $phone,mixed $p,float $started){
  if(!is_array($p)||(!is_int($p['platform']??null)&&!is_float($p['platform']??null))||$p['platform']!=4){throw new ProtocolException('Invalid CAPTCHA proof');}
  foreach(['ticket'=>16384,'randstr'=>1024] as $k=>$limit){$v=$p[$k]??null;if(!is_string($v)||$v===''||strlen($v)>$limit||preg_match('/[\x00-\x20\x7f]/',$v)){throw new ProtocolException('Invalid CAPTCHA proof');}}
  if(str_starts_with($p['ticket'],'terror_')||str_starts_with($p['ticket'],'trerror_')){throw new ProtocolException('Unverified CAPTCHA fallback');}
  foreach(['ret','errorCode'] as $k){if(array_key_exists($k,$p)&&((!is_int($p[$k])&&!is_float($p[$k]))||$p[$k]!=0)){throw new ProtocolException('CAPTCHA verification failed');}}
  foreach(['appkey'=>SliderSession::APPKEY,'scene'=>SliderSession::SCENE] as $k=>$v){if(array_key_exists($k,$p)&&$p[$k]!==$v){throw new ProtocolException('CAPTCHA context mismatch');}$p[$k]=$v;}
  if(strlen(json_encode($p,JSON_THROW_ON_ERROR))>32768){throw new ProtocolException('CAPTCHA proof too large');}$this->proof=$p;$this->deadline=$started+120;
 }
 public function __debugInfo():array{return ['proof'=>'redacted'];}
 public function consume(string $phone):array {if($phone!==$this->phone||$this->proof===null||hrtime(true)/1e9>=$this->deadline){throw new ProtocolException('CAPTCHA ticket expired, consumed or bound to another phone');}$p=$this->proof;$this->proof=null;return $p;}
}
