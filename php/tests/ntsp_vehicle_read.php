<?php
declare(strict_types=1);
use CheryVehicleSDK\{Client,Transport,SdkException,ProtocolException,BusinessException,VehicleState};
final class ExplicitNTSPReadTransport implements Transport {
 public array $calls=[];
 public function __construct(private string $reply){}
 public function request(string $method,string $url,array $headers,?string $body,float $timeout):array{$this->calls[]=['method'=>$method,'url'=>$url,'headers'=>$headers,'body'=>json_decode($body,true,512,JSON_THROW_ON_ERROR)];return ['status'=>200,'body'=>$this->reply];}
}
$explicitSession=['version'=>1,'app'=>['accessToken'=>'fixture-app'],'sdk'=>['sdk_token'=>'fixture-sdk','userId'=>'fixture-user']];
$http=new ExplicitNTSPReadTransport('{"code":"000000","body":{"chargingState":"0"}}');$client=new Client(transport:$http);$client->importSession($explicitSession);$params=['scope'=>'current','vin'=>VIN];$value=$client->queryNtspVehicle(VIN,'/asd/v1/vehicle/charge',$params);
check($value['chargingState']==='0'&&count($http->calls)===1,'explicit NTSP one request');$request=$http->calls[0];check(str_ends_with($request['url'],'/asd/v1/vehicle/charge')&&!str_contains($request['url'],'car-manage'),'explicit NTSP skips catalog');check($request['headers']['Authorization']==='fixture-sdk'&&$request['headers']['userId']==='fixture-user'&&$request['headers']['sign']!=='','explicit NTSP retains authorization');check($request['body']===$params&&$params===['scope'=>'current','vin'=>VIN],'explicit NTSP parameter copy');
$http=new ExplicitNTSPReadTransport('{}');$client=new Client(transport:$http);$client->importSession($explicitSession);
foreach(['',strtolower(VIN),VIN."\n",substr(VIN,0,16),substr_replace(VIN,'I',1,1),substr_replace(VIN,'O',1,1),substr_replace(VIN,'Q',1,1)] as $invalid){try{$client->queryNtspVehicle($invalid,'/asd/v1/rt/data');check(false,'invalid explicit VIN');}catch(SdkException){check(true,'invalid explicit VIN rejected');}}
foreach(['/asc/v1/vc/lockControl','/asd/v1/rt/data?extra=1','https://example.invalid/asd/v1/rt/data'] as $path){try{$client->queryNtspVehicle(VIN,$path);check(false,'write/nonallowlisted path');}catch(SdkException){check(true,'write/nonallowlisted path rejected');}}
foreach([null,true,'other',VIN."\n"] as $conflict){try{$client->queryNtspVehicle(VIN,'/asd/v1/rt/data',['vin'=>$conflict]);check(false,'conflicting VIN');}catch(SdkException){check(true,'conflicting VIN rejected');}}
check(count($http->calls)===0,'explicit preflight without network');
foreach([['vin'=>VIN,'electricitySurplus'=>'42'],json_encode(['vin'=>VIN,'electricitySurplus'=>'42'],JSON_THROW_ON_ERROR)] as $body){$http=new ExplicitNTSPReadTransport(json_encode(['code'=>'000000','body'=>$body],JSON_THROW_ON_ERROR));$client=new Client(transport:$http);$client->importSession($explicitSession);$state=$client->readNtspState(VIN);check($state instanceof VehicleState&&$state->values['vin']===VIN&&$state->values['electricitySurplus']==='42'&&count($http->calls)===1,'explicit state return type/VIN');check(str_ends_with($http->calls[0]['url'],'/asd/v1/rt/data'),'explicit state route');}
foreach([['vin'=>'wrong'],[],null] as $body){$http=new ExplicitNTSPReadTransport(json_encode(['code'=>'000000','body'=>$body],JSON_THROW_ON_ERROR));$client=new Client(transport:$http);$client->importSession($explicitSession);try{$client->readNtspState(VIN);check(false,'state VIN mismatch');}catch(ProtocolException){check(count($http->calls)===1,'state VIN mismatch rejected');}}
$http=new ExplicitNTSPReadTransport('{"code":"A_FIXTURE_DENIED","message":"fixture denial"}');$client=new Client(transport:$http);$client->importSession($explicitSession);try{$client->readNtspState(VIN);check(false,'explicit read denied');}catch(BusinessException $e){check($e->businessCode==='A_FIXTURE_DENIED'&&$e->serverMessage==='fixture denial'&&count($http->calls)===1,'explicit read error retained');}
foreach(['lock','unlock','window_open','window_close','window_vent','air_on','air_off'] as $action){
 $http=new ExplicitNTSPReadTransport('{"code":"A00079"}');$client=new Client(transport:$http);$client->importSession($explicitSession);
 $ticket=$client->qqControl(VIN,$action);check($ticket->accepted&&count($http->calls)===1,'QQ single submission');
 $request=$http->calls[0];check(str_contains($request['url'],'/asc/v1/vc/')&&$request['body']['vin']===VIN,'QQ skips catalog');
 if($action==='air_on'){check($request['body']['temperature']==='25'&&$request['body']['times']==='5','QQ air defaults');}
 foreach([[VIN,'find_car'],[VIN."\n",'lock']] as [$v,$a]){try{$client->qqControl($v,$a);check(false,'QQ invalid accepted');}catch(SdkException){}}
 check(count($http->calls)===1,'QQ invalid avoids network');
}
foreach([true,false] as $enabled){
 $http=new ExplicitNTSPReadTransport('{"code":"A00079"}');$client=new Client(transport:$http);$client->importSession($explicitSession);
 $client->setQQChargeSchedule(VIN,'23:55','09:00',[1,2,3,4,5,6,7],$enabled);
 $b=$http->calls[0]['body'];check($b['mainSwitch']===(int)$enabled&&$b['chargeAppointPlans'][0]['startTime']===1435&&$b['chargeAppointPlans'][0]['timeConsuming']===545,'QQ charging schedule minutes');
 foreach([['24:00','09:00',[1]],['23:55','09:00',[]],['23:55','09:00',[1,1]]] as [$start,$end,$days]){try{$client->setQQChargeSchedule(VIN,$start,$end,$days);check(false,'invalid schedule');}catch(SdkException){}}
 try{$client->controlQQCharging(VIN,true);check(false,'unguarded charge');}catch(SdkException){}check(count($http->calls)===1,'invalid charging avoids network');
 $client->controlQQCharging(VIN,$enabled,true);$req=$http->calls[1];check(str_ends_with($req['url'],'/chargeStartStopControl')&&$req['body']['controlType']===($enabled?'1':'0'),'QQ charging start/stop');
}
echo "PASS: $count total checks including explicit NTSP and QQ controls\n";
