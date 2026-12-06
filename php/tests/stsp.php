<?php
declare(strict_types=1);
use CheryVehicleSDK\{STSP,Client,Transport,Crypto,MemoryStore,SdkException,BusinessException};
$stspPrivate=openssl_pkey_new(['private_key_bits'=>2048,'private_key_type'=>OPENSSL_KEYTYPE_RSA]);$details=openssl_pkey_get_details($stspPrivate);
$stspConfig=['base_url'=>'https://stsp.invalid','app_id'=>'fixture','app_secret'=>'secret','public_key_base64'=>preg_replace('/-----[^-]+-----|\s/','',$details['key']),'brand'=>'chery'];$pub=STSP::publicKey($stspConfig);
$plain=str_repeat('fixture-中文',100);try{STSP::rsaEncrypt($plain,$pub);check(false,'STSP oversized RSA accepted');}catch(SdkException){check(true,'STSP oversized RSA rejected');}
$encrypted=STSP::rsaEncrypt(str_repeat('x',245),$pub);openssl_private_decrypt($encrypted,$recovered,$stspPrivate,OPENSSL_PKCS1_PADDING);check($recovered===str_repeat('x',245),'STSP single RSA request');
function stspSeal(string $plain,OpenSSLAsymmetricKey $private):string{$out='';foreach(str_split($plain,245) as $part){openssl_private_encrypt($part,$cipher,$private,OPENSSL_PKCS1_PADDING);$out.=$cipher;}return $out;}
check(STSP::rsaRecover(stspSeal($plain,$stspPrivate),$pub)===$plain,'STSP public RSA recovery');$key='0123456789abcdef';check(STSP::aes(STSP::aes($plain,$key),$key,true)===$plain,'STSP AES');
$fields=['body'=>' {} ','apiCode'=>'/read','timestamp'=>'1','appId'=>'id','randomstr'=>'n','transationid'=>'t'];check(STSP::sign($fields,'secret')===strtoupper(base64_encode(hash('sha256','apiCode=/read&appId=id&body={}&randomstr=n&timestamp=1&transationid=t&secretKey=secret',true))),'STSP signature');
foreach(['rsa','aes'] as $mode){try{$mode==='rsa'?STSP::rsaRecover(str_repeat("\0",256),$pub):STSP::aes(str_repeat("\0",16),$key,true);check(false,'STSP malformed padding accepted');}catch(SdkException){check(true,'STSP padding rejected');}}
final class STSPTransport implements Transport {
 public int $auths=0;public int $reads=0;public bool $wrong=false;public bool $fail=false;public string $token='fixture-sdk';
 public function __construct(private OpenSSLAsymmetricKey $private){}
 public function request(string $method,string $url,array $headers,?string $body,float $timeout):array{
  if(str_contains($url,'car-manage/list')){return ['status'=>200,'body'=>'{"status":200,"data":[{"vin":"'.VIN.'","platform":2}]}'];}
  check(str_starts_with($url,'https://stsp.invalid/app-vehicle/'),'STSP route');$auth=str_ends_with($url,'sdkAuth');$wire=json_decode($body,true,512,JSON_THROW_ON_ERROR);$raw=base64_decode($wire['body'],true);$key=substr(md5('fixture-aes-secret'),8,16);
  if($auth){$this->auths++;openssl_private_decrypt($raw,$plain,$this->private,OPENSSL_PKCS1_PADDING);}else{$this->reads++;$plain=STSP::aes($raw,$key,true);}$data=json_decode($plain,true,512,JSON_THROW_ON_ERROR);$sign=$wire['sign'];unset($wire['sign']);$wire['body']=$plain;check($sign===STSP::sign($wire,'secret'),'STSP wire sign');check(strlen($wire['randomstr'])===32&&strlen($wire['transationid'])===29,'STSP metadata');check($headers['Access_token']===$this->token&&$headers['channel_code']==='chery'&&!isset($headers['Authorization']),'STSP header identity');
  if($this->fail){return ['status'=>200,'body'=>'{"status":"FAILED","errorCode":616,"errorMessage":"failed","extMessage":"detail"}'];}
  if($auth){check($data['userId']==='stsp-user'&&$data['phoneSn']==='device'&&$data['osType']==='ANDROID'&&$data['osVersion']==='33'&&$data['deviceToken']==='','STSP sdkAuth body');$result=['aesKey'=>'fixture-aes-secret','userId'=>'auth-user'];}
  else{check($data===['userId'=>'auth-user','vin'=>VIN],'STSP read body');$result=str_ends_with($url,'getVehFuns')?['funs'=>[['cmdId'=>'1','cmdCode'=>'READ']],'modelCode'=>'synthetic']:['vin'=>$this->wrong?'LVVTEST0000000002':VIN,'soc'=>0,'electricEnduranceMileage'=>123,'latitude'=>31,'longitude'=>121,'doorLock'=>'1','trunkDoor'=>'2','customRaw'=>'retained'];}
  $raw=$auth?stspSeal(Crypto::json($result),$this->private):STSP::aes(Crypto::json($result),$key);return ['status'=>200,'body'=>Crypto::json(['status'=>'SUCCEED','errorCode'=>200,'body'=>" \n\t".base64_encode($raw)."\r\n"])];
 }
}
$http=new STSPTransport($stspPrivate);$store=new MemoryStore();$client=new Client(store:$store,transport:$http);$session=['version'=>1,'device_id'=>'device','app'=>['accessToken'=>'fixture-app'],'sdk'=>['sdk_token'=>'fixture-sdk','userId'=>'base-user','stspUserId'=>'stsp-user']];$client->importSession($session);$r=new ReflectionProperty(Client::class,'stspConfig');$r->setValue($client,$stspConfig);
$state=$client->state(VIN);check($state->values['electricitySurplus']===0&&$state->values['electricitymileage']===123&&!isset($state->values['latitude'])&&$state->values['customRaw']==='retained','STSP state normalization');check($state->values['doorLock']==='0'&&$state->values['trunkDoor']==='0'&&$state->values['stspRawDoorLock']==='1','STSP enums');$safe=json_encode($state);check(!str_contains($safe,'lat')&&!str_contains($safe,'lon'),'STSP safe location');check(isset($client->permissions(VIN)['funs'])&&$http->auths===1&&$http->reads===2,'STSP permissions and auth cache');
$session['sdk']['sdk_token']='changed';$http->token='changed';$client->importSession($session);$client->state(VIN);check($http->auths===2,'STSP token refresh reauth');$before=$http->reads;try{$client->submitUnverified('find_car',['controlType'=>4],VIN,true);check(false,'STSP control allowed');}catch(SdkException){}check($http->reads===$before,'STSP rejects control without request');$http->wrong=true;try{$client->state(VIN);check(false,'STSP wrong VIN accepted');}catch(SdkException){}$http->wrong=false;$http->fail=true;$before=$http->reads;try{$client->state(VIN);check(false,'STSP failed status accepted');}catch(BusinessException $e){check($e->businessCode==='616'&&$e->serverMessage==='failed; detail','STSP error details');}check($http->reads===$before+1,'STSP no retry');$cache=json_encode($store->load());check(!str_contains($cache,'fixture-aes-secret')&&!str_contains($cache,'auth-user'),'STSP auth stays in memory');$client->clearSession();$r=new ReflectionProperty(Client::class,'stspAuth');check($r->getValue($client)===[],'STSP logout drops cache');
echo "PASS: $count checks including STSP\n";

foreach(['Zm9v!',"Zm9v\v",'Zm9v='] as $invalid){try{STSP::decodeBody($invalid);check(false,'STSP invalid base64 accepted');}catch(SdkException){check(true,'STSP invalid base64 rejected');}}

foreach([['1','2','0','0'],['2','1','1','1'],['0','0','0xFFFF','0xFFFF']] as [$door,$trunk,$expectedDoor,$expectedTrunk]){$normalized=STSP::state(['doorLock'=>$door,'trunkDoor'=>$trunk]);check($normalized['doorLock']===$expectedDoor&&$normalized['trunkDoor']===$expectedTrunk&&$normalized['stspRawDoorLock']===$door&&$normalized['stspRawTrunkDoor']===$trunk,'STSP enum alternatives');}
echo "PASS: $count final checks including STSP strict decoding and enums\n";

$session['sdk']['stspUserId']=null;$client->importSession($session);$before=$http->reads+$http->auths;try{$client->permissions(VIN);check(false,'STSP nil identity accepted');}catch(SdkException){}check($http->reads+$http->auths===$before,'STSP nil identity no auth request');
echo "PASS: $count final checks including STSP RSA bounds and nil identity\n";
final class STSPControlTransport implements Transport {
 public int $commands=0;public int $results=0;public string $failure='';
 public function __construct(public string $action){}
 public function request(string $method,string $url,array $headers,?string $body,float $timeout):array{
  if(str_contains($url,'car-manage/list')){return ['status'=>200,'body'=>'{"status":200,"data":[{"vin":"'.VIN.'","platform":2}]}'];}
  $wire=json_decode($body,true,512,JSON_THROW_ON_ERROR);$data=json_decode(STSP::aes(STSP::decodeBody($wire['body']),'0123456789abcdef',true),true,512,JSON_THROW_ON_ERROR);
  if(str_ends_with($url,'remoteControl')){$this->commands++;check($data['userId']==='auth-user'&&$data['vin']===VIN&&$data['modelCode']==='KX65EV'&&$data['pcode']==='','STSP control identity');$cmd=$data['command'];
   if($this->action==='lock'){check($cmd===['code'=>'Fortification','value'=>'0'],'STSP lock command');}
   elseif($this->action==='on'){check($cmd['code']==='AutoAirConditioner'&&$cmd['value']===1&&count($cmd['extCmd'])===2&&$cmd['extCmd'][0]===['code'=>'mainAcTemperature','value'=>24.0]&&$cmd['extCmd'][1]===['code'=>'viceAcTemperature','value'=>24.0],'STSP air on temperature');}
   else{check($cmd===['code'=>'AutoAirConditioner','value'=>0],'STSP air off');}
   if($this->failure==='transport'){throw new \CheryVehicleSDK\TransportException('lost');}if($this->failure==='http'){return ['status'=>503,'body'=>'{}'];}if($this->failure==='400'){return ['status'=>400,'body'=>'{}'];}if($this->failure==='business'){return ['status'=>200,'body'=>'{"status":"FAILED","errorCode":616,"errorMessage":"failed"}'];}if($this->failure==='malformed'){return ['status'=>200,'body'=>'{}'];}
   $result=['sendId'=>'fixture-send'];
  }else{check(str_ends_with($url,'remote/result'),'STSP receipt route');$this->results++;check($data===['userId'=>'auth-user','vin'=>VIN,'sendId'=>'fixture-send'],'STSP receipt identity');$result=['sendId'=>'fixture-send','status'=>'CMD_SUCCEED'];}
  return ['status'=>200,'body'=>Crypto::json(['status'=>'SUCCEED','errorCode'=>200,'body'=>base64_encode(STSP::aes(Crypto::json($result),'0123456789abcdef'))])];
 }
}
function stspControlClient(STSPControlTransport $http,array $config):Client{$c=new Client(transport:$http);$c->importSession(['version'=>1,'device_id'=>'device','app'=>['accessToken'=>'fixture-app'],'sdk'=>['sdk_token'=>'fixture-sdk','userId'=>'base-user','stspUserId'=>'stsp-user']]);$r=new ReflectionProperty(Client::class,'stspConfig');$r->setValue($c,$config);$r=new ReflectionProperty(Client::class,'stspAuth');$r->setValue($c,['binding'=>Crypto::json(['fixture-sdk','stsp-user','device']),'userId'=>'auth-user','key'=>'0123456789abcdef']);return $c;}
foreach(['lock','on','off'] as $action){$http=new STSPControlTransport($action);$c=stspControlClient($http,$stspConfig);$ticket=$action==='lock'?$c->lock(VIN):$c->submitUnverified('air',['airType'=>'0','airControlType'=>$action==='on'?'1':'0','temperature'=>'24','times'=>'5'],VIN,true);check($ticket->platform===2&&$ticket->seq==='fixture-send'&&$ticket->accepted,'STSP accepted ticket');check($c->commandResult($ticket)->status==='success'&&$http->commands===1&&$http->results===1,'STSP control then receipt');}
foreach(['transport','http','400','business','malformed'] as $failure){$http=new STSPControlTransport('lock');$http->failure=$failure;$c=stspControlClient($http,$stspConfig);try{$c->lock(VIN);check(false,'STSP failed command accepted');}catch(SdkException $e){check(($e instanceof \CheryVehicleSDK\CommandUncertainException)===in_array($failure,['transport','http','malformed'],true),'STSP uncertain classification');}check($http->commands===1,'STSP command no resend');}
foreach([['airType'=>'0','airControlType'=>'1','temperature'=>'24','mSeatHeating'=>'0'],['airType'=>'1','airControlType'=>'0'],['airType'=>'0','airControlType'=>'1']] as $params){try{STSP::command('air',$params);check(false,'STSP cabin params accepted');}catch(SdkException){check(true,'STSP cabin params rejected');}}
$ticket=new \CheryVehicleSDK\CommandTicket(VIN,'fixture-send','lock',true,2);foreach([['fixture-send','CMD_SUCCEED','success'],['fixture-send','CMD_START_SUCCEED','success'],['fixture-send','CMD_PROCESSING','pending'],['fixture-send','CMD_FAILED','failed'],['other','CMD_SUCCEED','pending'],['fixture-send','','failed']] as [$send,$status,$expected]){$result=STSP::result(['sendId'=>$send,'status'=>$status,'failedReason'=>'reason'],$ticket);check($result->status===$expected&&($expected!=='failed'||$result->message==='reason'),'STSP receipt matching');}
echo "PASS: $count final checks including STSP controls\n";

foreach(['15.9','32.1','NaN','INF',''] as $temperature){try{STSP::command('air',['airType'=>'0','airControlType'=>'1','temperature'=>$temperature]);check(false,'STSP invalid temperature accepted');}catch(SdkException){check(true,'STSP invalid temperature rejected');}}
foreach(['16','24.5','32'] as $temperature){check(isset(STSP::command('air',['airType'=>'0','airControlType'=>'1','temperature'=>$temperature])['extCmd']),'STSP boundary temperature accepted');}
echo "PASS: $count checks including STSP temperature bounds\n";
