<?php
declare(strict_types=1);
use CheryVehicleSDK\{Transport,ZhiyunClient,ZhiyunException};
final class ZhiyunFake implements Transport {
 public array $calls=[];
 public function __construct(private array $replies){}
 public function request(string $method,string $url,array $headers,?string $body,float $timeout):array{$this->calls[]=json_decode($body,true,512,JSON_THROW_ON_ERROR);return ['status'=>200,'body'=>json_encode(array_shift($this->replies),JSON_THROW_ON_ERROR)];}
}
$fixtures=json_decode(file_get_contents(__DIR__.'/zhiyun_vectors.json'),true,512,JSON_THROW_ON_ERROR);
foreach($fixtures['cases'] as $v){[$code,$p]=ZhiyunClient::prepareCommand($v['action'],$v['params']);check($code===$v['instruction'] && $p==$v['expected'],'Zhiyun wire '.$v['action']);}
$session=['protocol'=>'zhiyun0300','version'=>1,'device_id'=>'own-device','global_id'=>'fixture-session'];
$cars=['resultCode'=>'0200','data'=>['vehicleList'=>[['vin'=>VIN]]]];$accepted=['resultCode'=>'0200','data'=>['result'=>'1','seq'=>'fixture-seq']];
$state=fn(string $seq,string $r)=>['resultCode'=>'0200','data'=>['vin'=>VIN,'seq'=>$seq,'result'=>$r,'msg'=>'fixture']];
$h=new ZhiyunFake([$cars,$accepted,$state('old','0'),$state('fixture-seq','5'),$state('fixture-seq','0')]);$c=new ZhiyunClient($session,$h);$t=$c->submit('lock',VIN,'native_passwordless');
try{$c->submit('lock',VIN,'native_passwordless');check(false,'duplicate accepted');}catch(ZhiyunException $e){check($e->kind==='unresolved','duplicate blocked');}
foreach(['pending','requires_vehicle_confirmation','succeeded'] as $status){check($c->receipt($t)['status']===$status,'Zhiyun receipt');}
check(!isset($h->calls[1]['data']['safePasswd'])&&$h->calls[1]['data']['passwordType']==='2','native credential');
$h=new ZhiyunFake([$cars,['resultCode'=>'0200','data'=>['result'=>'1']]]);$c=new ZhiyunClient($session,$h);
try{$c->submit('lock',VIN,'native_passwordless');check(false,'missing seq');}catch(ZhiyunException $e){check($e->kind==='uncertain','uncertain seq');}
try{$c->submit('lock',VIN,'native_passwordless');check(false,'uncertain retry');}catch(ZhiyunException $e){check($e->kind==='unresolved'&&count($h->calls)===2,'no resubmit');}
$h=new ZhiyunFake([['resultCode'=>'0200'],['resultCode'=>'0843','resultMsg'=>'device challenge']]);$c=new ZhiyunClient($session,$h);
try{$c->login('00000000000','123456');check(false,'challenge');}catch(ZhiyunException $e){check($e->businessCode==='0843'&&$e->serverMessage==='device challenge'&&count($h->calls)===2,'challenge retained');}
check($h->calls[0]['globalId']===''&&$c->exportSession()['global_id']==='','login context');
echo "PASS: $count total checks including Zhiyun\n";
