<?php
declare(strict_types=1);
use CheryVehicleSDK\{QQ,MemoryStore,BusinessException,Transport,Client,SdkException,HttpException};
$qv=json_decode(file_get_contents(__DIR__.'/qq_login_vectors.json'),true,512,JSON_THROW_ON_ERROR);
foreach($qv['encrypt_cases'] as $x){check(QQ::encrypt($x['plain'])===$x['encrypted'],'QQ encryption vector');}
foreach($qv['requests'] as $x){check(QQ::sign($x['body'],$qv['device_id'],$qv['timestamp'],$qv['nonce'])===$x['sign'],'QQ sign vector');}
final class QQTransport implements Transport {
 public int $calls=0;
 public function __construct(public array $expected,public string $response,public int $status=200){}
 public function request(string $method,string $url,array $headers,?string $body,float $timeout):array {
  $this->calls++;check($method==='POST'&&$url==='https://qq-app.mychery.com'.$this->expected['path'],'QQ endpoint');
  $data=json_decode($body,true,512,JSON_THROW_ON_ERROR);check($data===$this->expected['body'],'QQ payload types');
  foreach($headers as $k=>$v){check(!in_array(strtolower($k),['authorization','authorization2','x-rc-pwd'],true),'QQ no stale auth');}
  check($headers['sign']===QQ::sign($data,$headers['device-id'],$headers['timestamp'],$headers['nonce']),'QQ wire signature');
  check($headers['app-v']==='1.0.11'&&strlen($headers['nonce'])===10&&strlen($headers['tlogTraceId'])===32,'QQ metadata');
  return ['status'=>$this->status,'body'=>$this->response];
 }
}
$old=['version'=>1,'phone'=>'old','device_id'=>'synthetic-device','app'=>['accessToken'=>'old','refreshToken'=>'old-refresh'],'sdk'=>['sdk_token'=>'old-sdk']];
foreach($qv['requests'] as $x){$http=new QQTransport($x,'{"code":0,"data":{"imageBase64":"image","token":"new-token","tokenExpireTime":123,"refreshToken":"do-not-store"}}');$store=new MemoryStore();$c=new Client(store:$store,transport:$http);$c->importSession($old);$c->setControlCredential('old-control');
 switch($x['name']){case 'image':check($c->qqImageChallenge($qv['phone'])==='image','QQ image');break;case 'sms':$c->sendQQSMS($qv['phone'],$qv['image_code']);break;case 'login':$c->loginQQSMS($qv['phone'],$qv['code']);$s=$store->load();check($s['device_id']===$old['device_id']&&$s['sdk']===[]&&$s['app']===['accessToken'=>'new-token','expireAt'=>123],'QQ session replace');$raw=json_encode($s);check(!str_contains($raw,$qv['code'])&&!str_contains($raw,'refreshToken'),'QQ no OTP or refresh');$r=new ReflectionProperty(Client::class,'controlCredential');check($r->getValue($c)==='','QQ clears control credential');break;}
 check($http->calls===1,'QQ no retry');}
foreach(['{"code":42,"msg":"image expired"}','{"code":0,"data":{"token":"bad\\nheader"}}','{"code":0,"data":{"token":123}}','{"code":0,"data":{}}','[]'] as $body){$http=new QQTransport($qv['requests'][2],$body);$store=new MemoryStore();$c=new Client(store:$store,transport:$http);$c->importSession($old);$before=$store->load();try{$c->loginQQSMS($qv['phone'],$qv['code']);check(false,'QQ failure accepted');}catch(SdkException $e){if(str_contains($body,'42')){check($e instanceof BusinessException&&$e->businessCode==='42'&&$e->serverMessage==='image expired','QQ business details');}}check($http->calls===1&&$store->load()===$before,'QQ failure preserves session');}
$http=new QQTransport($qv['requests'][2],'{}',503);$c=new Client(transport:$http);$c->importSession($old);try{$c->loginQQSMS($qv['phone'],$qv['code']);check(false,'QQ HTTP');}catch(HttpException){}check($http->calls===1,'QQ HTTP no retry');
$http=new QQTransport([], '{}');$c=new Client(transport:$http);
foreach(['0000000000',"00000000000\n",'０００００００００００'] as $p){try{$c->qqImageChallenge($p);check(false,'QQ phone accepted');}catch(SdkException){}}
foreach(['123','123456789',"1234\n",'１２３４'] as $code){try{$c->loginQQSMS($qv['phone'],$code);check(false,'QQ code accepted');}catch(SdkException){}}
foreach(['',' ',"a\n",str_repeat('中',33),"a\x7f"] as $image){try{$c->sendQQSMS($qv['phone'],$image);check(false,'QQ image accepted');}catch(SdkException){}}
foreach(['',"bad\r\n","\x7f"] as $id){$c->importSession(array_replace($old,['device_id'=>$id]));try{$c->qqImageChallenge($qv['phone']);check(false,'QQ device accepted');}catch(SdkException){}}
check($http->calls===0,'QQ invalid inputs avoid network');
echo "PASS: $count checks including QQ login\n";
final class QQFailStore implements \CheryVehicleSDK\SessionStore {
 public array $value=[];public bool $fail=false;
 public function load():?array{return $this->value?:null;}
 public function save(array $session):void{if($this->fail){throw new SdkException('cache unavailable');}$this->value=$session;}
 public function clear():void{$this->value=[];}
}
$store=new QQFailStore();$http=new QQTransport($qv['requests'][2],'{"code":0,"data":{"token":"new-token","refreshToken":"discard"}}');$c=new Client(store:$store,transport:$http);$c->importSession($old);$c->setControlCredential('keep');$before=$store->value;$store->fail=true;
try{$c->loginQQSMS($qv['phone'],$qv['code']);check(false,'QQ cache failure accepted');}catch(SdkException){}
$r=new ReflectionProperty(Client::class,'session');check($r->getValue($c)===$before,'QQ cache failure keeps memory');$r=new ReflectionProperty(Client::class,'controlCredential');check($r->getValue($c)==='keep','QQ cache failure keeps credential');
$store->fail=false;$c->loginQQSMS($qv['phone'],$qv['code']);check($store->value['app']===['accessToken'=>'new-token'],'QQ missing expiry omitted');try{$c->refreshAppToken();check(false,'QQ legacy refresh');}catch(SdkException){}check($http->calls===2,'QQ cannot invoke legacy refresh');
echo "PASS: $count final checks including QQ cache failure\n";
final class QQVehicleTransport implements Transport {
 public int $calls=0;
 public function __construct(public string $data){}
 public function request(string $method,string $url,array $headers,?string $body,float $timeout):array {
  $this->calls++;check($method==='GET'&&$url==='https://qq-app.mychery.com/iapp/appUserCar/v2/myCarList'&&$body===null,'QQ vehicle GET');
  check($headers['Authorization2']==='old'&&!isset($headers['Authorization'])&&!isset($headers['x-Rc-Pwd']),'QQ vehicle account auth');
  return ['status'=>200,'body'=>'{"code":0,"data":'.$this->data.'}'];
 }
}
foreach(['[{"vinCode":"LAAAAAAAAAAAAAAAA"}]','[]'] as $rows){$h=new QQVehicleTransport($rows);$c=new Client(transport:$h);$c->importSession($old);$cars=$c->qqVehicles();check(count($cars)===($rows==='[]'?0:1)&&$h->calls===1,'QQ no cross-account fallback');}
foreach(['null','[{}]','[{"vinCode":"wrong"}]'] as $rows){$h=new QQVehicleTransport($rows);$c=new Client(transport:$h);$c->importSession($old);try{$c->qqVehicles();check(false,'invalid QQ vehicle list');}catch(\CheryVehicleSDK\ProtocolException){}}
echo "PASS: $count checks including QQ vehicle discovery\n";
