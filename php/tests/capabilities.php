<?php
declare(strict_types=1);
use CheryVehicleSDK\{VehicleCapabilities,ZhiyunClient,ZhiyunException,Transport};
$f=json_decode(file_get_contents(__DIR__.'/vehicle_capability_vectors.json'),true,512,JSON_THROW_ON_ERROR);
foreach($f['path_cases'] as $r){$before=$r['body'];check(VehicleCapabilities::zhiyunPermission($r['body'],$r['path'])===$r['expected'],'Zhiyun path tri-state');check($before===$r['body'],'permission tree unchanged');}
foreach($f['listed_cases'] as $r){$before=$r['body'];check(VehicleCapabilities::cheryPermissionListed($r['body'],$r['id'])===$r['expected'],'Chery permission membership');check($before===$r['body'],'flat permissions unchanged');}
foreach($f['profile_cases'] as $r){$before=[$r['vehicle'],$r['permissions']];$actual=VehicleCapabilities::profile($r['vehicle'],$r['protocol'],$r['permissions']);check(normalizedSame($actual,$r['expected']),'vehicle profile');check($before===[$r['vehicle'],$r['permissions']],'profile input unchanged');check($actual['electric_tailgate_hardware']===null,'hardware unknown');}
foreach([[],[''],['1','2','3','4','5','6','7','8','9']] as $path){try{VehicleCapabilities::zhiyunPermission([],$path);check(false,'invalid path');}catch(ZhiyunException $e){check($e->kind==='invalid_input','invalid path rejected');}}
foreach([true,false,-1,1.5,INF,NAN,1e30,9007199254740992,'-1','1.0',''] as $code){check(VehicleCapabilities::code($code)===null,'invalid code');}check(VehicleCapabilities::code(' 00717 ')==='00717','leading zeros');
try{VehicleCapabilities::profile([],'other');check(false,'unknown protocol');}catch(ZhiyunException){check(true,'unknown protocol rejected');}
final class CapabilityFake implements Transport {
 public array $calls=[];
 public function __construct(private array $replies){}
 public function request(string $method,string $url,array $headers,?string $body,float $timeout):array{$this->calls[]=json_decode($body,true,512,JSON_THROW_ON_ERROR);return ['status'=>200,'body'=>array_shift($this->replies)];}
}
$session=['protocol'=>'zhiyun0300','version'=>1,'device_id'=>'own-device','global_id'=>'fixture'];
foreach(['1',0,true,'2',null] as $flag){$car=['vin'=>VIN,'isBluetoothAuth'=>$flag];$cars=json_encode(['resultCode'=>'0200','data'=>['vehicleList'=>[$car]]],JSON_THROW_ON_ERROR);$h=new CapabilityFake([$cars,'{"resultCode":"0200","data":{"authoriy":{"children":[]}}}']);$c=new ZhiyunClient($session,$h);$value=$c->permissions(VIN);check(is_array($value)&&count($h->calls)===2&&$h->calls[0]['serviceType']==='900'&&$h->calls[1]['serviceType']==='972','read service 972');$data=$h->calls[1]['data'];check($data['vin']===VIN,'bound VIN');$expected=VehicleCapabilities::code($flag);if(in_array($expected,['0','1'],true)){check($data['isBluetoothAuth']===$expected,'metadata flag');}else{check(!array_key_exists('isBluetoothAuth',$data),'unknown flag omitted');}}
$h=new CapabilityFake([]);$c=new ZhiyunClient($session,$h);try{$c->permissions('');check(false,'empty VIN');}catch(ZhiyunException){check(count($h->calls)===0,'empty VIN preflight');}
foreach([[],[['vin'=>'other']],[['vin'=>VIN],['vin'=>VIN]]] as $list){$h=new CapabilityFake([json_encode(['resultCode'=>'0200','data'=>['vehicleList'=>$list]],JSON_THROW_ON_ERROR)]);$c=new ZhiyunClient($session,$h);try{$c->permissions(VIN);check(false,'unbound/ambiguous VIN');}catch(ZhiyunException){check(count($h->calls)===1,'VIN preflight');}}
$cars=json_encode(['resultCode'=>'0200','data'=>['vehicleList'=>[['vin'=>VIN]]]],JSON_THROW_ON_ERROR);
foreach(['{"resultCode":"0838","resultMsg":"fixture denial"}','{"resultCode":"0200","data":[]}','{"resultCode":"0200","data":null}','{"resultCode":"0200","data":"invalid"}'] as $reply){$h=new CapabilityFake([$cars,$reply]);$c=new ZhiyunClient($session,$h);try{$c->permissions(VIN);check(false,'invalid reply');}catch(ZhiyunException){check(count($h->calls)===2,'no permission retry');}foreach($h->calls as $call){check($call['serviceType']!=='970','no vehicle control');}}
$h=new CapabilityFake([$cars,'{"resultCode":"0200","data":{}}']);$c=new ZhiyunClient($session,$h);check($c->permissions(VIN)===[],'empty object accepted');
echo "PASS: $count total checks including capability permissions\n";
