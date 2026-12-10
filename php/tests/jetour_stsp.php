<?php
declare(strict_types=1);
require_once __DIR__.'/../autoload.php';
use CheryVehicleSDK\{JetourStspClient,STSP,Crypto,Transport,SdkException,BusinessException};
$jetourChecks=0;
function jetourCheck(bool $value,string $message):void {global $jetourChecks;$jetourChecks++;if(!$value){throw new RuntimeException($message);}}
function jetourReject(callable $call,string $message):void {try{$call();}catch(SdkException){jetourCheck(true,$message);return;}throw new RuntimeException($message);}
$vectors=json_decode(file_get_contents(__DIR__.'/../../protocol/jetour_stsp_vectors.json'),true,512,JSON_THROW_ON_ERROR);
foreach($vectors['crypto'] as $vector){
 jetourCheck(STSP::sign($vector['fields'],$vector['appSecret'])===$vector['signature'],'shared signature');
 $key=substr(md5($vector['aesKeyInput']),8,16);jetourCheck(bin2hex($key)===$vector['sessionKeyHex'],'shared derived key');
 $cipher=STSP::aes($vector['plainJson'],$key);jetourCheck(base64_encode($cipher)===$vector['encryptedBody'],'shared encryption');
 jetourCheck(STSP::aes($cipher,$key,true)===$vector['plainJson'],'shared decryption');
}
$state=JetourStspClient::normalizeState($vectors['state']['input']);foreach($vectors['state']['expected'] as $field=>$value){jetourCheck(array_key_exists($field,$state)&&$state[$field]===$value,'state vector '.$field);}

final class JetourStspFakeTransport implements Transport {
 public int $calls=0;public int $auths=0;public int $states=0;public string $token='fixture-token';public string $device='fixture-device';public string $mode='';public array $lastAuth=[];
 public function __construct(public OpenSSLAsymmetricKey $private){}
 public function request(string $method,string $url,array $headers,?string $body,float $timeout):array {
  $this->calls++;jetourCheck($method==='POST'&&parse_url($url,PHP_URL_HOST)==='jetour.invalid','fixed HTTPS endpoint');
  foreach(['tenantId','channelCode','channel_code','X-BIZ-BRAND'] as $field){jetourCheck(($headers[$field]??null)==='jetour','runtime brand '.$field);}
  jetourCheck(($headers['Access_token']??null)===$this->token,'current SDK token');
  $wire=json_decode($body,true,512,JSON_THROW_ON_ERROR);$path=parse_url($url,PHP_URL_PATH);$auth=str_ends_with($path,'sdkAuth');$raw=base64_decode($wire['body'],true);$key=substr(md5('fixture-aes-'.$this->token),8,16);
  if($auth){$this->auths++;jetourCheck(openssl_private_decrypt($raw,$plain,$this->private,OPENSSL_PKCS1_PADDING),'RSA request decrypt');}
  else{$plain=STSP::aes($raw,$key,true);}
  $data=json_decode($plain,true,512,JSON_THROW_ON_ERROR);$sign=$wire['sign'];unset($wire['sign']);$wire['body']=$plain;
  jetourCheck($sign===STSP::sign($wire,'fixture-secret')&&$wire['apiCode']===$path,'wire sign with plaintext body');
  if($this->mode==='business'){return ['status'=>200,'body'=>'{"status":"FAILED","errorCode":616,"errorMessage":"denied"}'];}
  if($auth){
   $this->lastAuth=$data;jetourCheck($data['userId']===''&&$data['phoneSn']===md5($this->device)&&$data['osType']==='ANDROID','sdkAuth stable identity');
   $value=['userId'=>'user-'.$this->token,'aesKey'=>'fixture-aes-'.$this->token];
  }elseif(str_ends_with($path,'queryBindList')){
   jetourCheck($data===['brandCode'=>'JETOUR','userId'=>'user-'.$this->token],'list identity');
   $value=['bindDtos'=>[['vin'=>'LVVTEST0000000001','modelCode'=>'bound']],
       'grantDtos'=>[['vin'=>'LVVTEST0000000001','modelCode'=>'grant','nickname'=>'shared-only'],['vin'=>'LVVTEST0000000002']]];
   if($this->mode==='duplicate'){$value['bindDtos'][]=$value['bindDtos'][0];}
  }elseif(str_ends_with($path,'queryVehStatusEV')){
   $this->states++;$value=['vin'=>$this->mode==='wrong-vin'?'LVVTEST0000000003':$data['vin'],'lockParameter'=>true,'unlockStatus'=>'1','soc'=>null,'trunkDoor'=>'2'];
  }elseif(str_ends_with($path,'getVehFuns')){$value=['funs'=>[],'modelCode'=>'fixture'];}
  else{throw new RuntimeException('Unexpected route');}
  if(!$auth&&$this->mode==='wrong-user'){$value['userId']='unrelated-account';}
  if($auth){$cipher='';foreach(str_split(Crypto::json($value),245) as $part){jetourCheck(openssl_private_encrypt($part,$piece,$this->private,OPENSSL_PKCS1_PADDING),'RSA fixture response');$cipher.=$piece;}}
  else{$cipher=STSP::aes(Crypto::json($value),$key);}
  if($this->mode==='bad-padding'){$cipher=str_repeat("\0",256);}
  $route=$this->mode==='prefixed'?'/jetour.mychery.com:86'.$path:($this->mode==='wrong-route'?'/evil.invalid'.$path:$path);
  return ['status'=>200,'body'=>Crypto::json(['status'=>'SUCCEED','errorCode'=>200,'apiCode'=>$route,'body'=>base64_encode($cipher)])];
 }
}
$private=openssl_pkey_new(['private_key_bits'=>2048,'private_key_type'=>OPENSSL_KEYTYPE_RSA]);$details=openssl_pkey_get_details($private);
$config=['base_url'=>'https://jetour.invalid','app_id'=>'fixture-app','app_secret'=>'fixture-secret','public_key_base64'=>preg_replace('/-----[^-]+-----|\s/','',$details['key']),'brand'=>'chery'];
$http=new JetourStspFakeTransport($private);$client=new JetourStspClient($http->token,$http->device,$http,20,$config);
jetourCheck($http->calls===0,'constructor has no network side effect');
$rows=$client->vehicles();jetourCheck(count($rows)===2&&$rows[0]['modelCode']==='bound'&&$rows[0]['jetourListSources']===['bound','granted']&&$rows[1]['jetourListSources']===['granted'],'bound and shared rows merge');
jetourCheck(!array_key_exists('nickname',$rows[0]),'shared fields never fill bound row');
$state=$client->state('LVVTEST0000000002');jetourCheck($state['doorLock']==='0'&&array_key_exists('electricitySurplus',$state)&&$state['electricitySurplus']===null,'shared VIN/null energy state');
jetourCheck($client->permissions('LVVTEST0000000001')['funs']===[]&&$http->auths===1,'permission/auth cache');
$http->token='second-token';$http->device='second-device';$client->updateCredentials($http->token,$http->device);$client->state('LVVTEST0000000001');jetourCheck($http->auths===2,'token/device invalidates session');
$before=$http->states;jetourReject(fn()=>$client->state('LVVTEST0000000003'),'foreign VIN rejected');jetourCheck($http->states===$before,'foreign VIN never sent');
$http->mode='wrong-vin';jetourReject(fn()=>$client->state('LVVTEST0000000001'),'state response VIN mismatch');
$http->mode='prefixed';$client->state('LVVTEST0000000001');
$http->mode='wrong-route';jetourReject(fn()=>$client->state('LVVTEST0000000001'),'foreign response prefix rejected');
$http->mode='business';$before=$http->calls;try{$client->vehicles();throw new RuntimeException('business failure accepted');}catch(BusinessException $error){jetourCheck($error->businessCode==='616','business code preserved');}jetourCheck($http->calls===$before+1,'business failure not retried');
$http->mode='duplicate';jetourReject(fn()=>$client->vehicles(),'same-group duplicate rejected');
$http->mode='wrong-user';jetourReject(fn()=>$client->vehicles(),'response account mismatch rejected');
$http->mode='bad-padding';$client->updateCredentials('third-token',$http->device);$http->token='third-token';$before=$http->auths;jetourReject(fn()=>$client->authenticate(),'bad RSA padding rejected');jetourCheck($http->auths===$before+1,'one auth attempt');
jetourCheck(!in_array('call',get_class_methods($client),true)&&!in_array('control',get_class_methods($client),true),'no generic call/control entry');
echo 'PASS: '.$jetourChecks." Jetour STSP checks\n";
