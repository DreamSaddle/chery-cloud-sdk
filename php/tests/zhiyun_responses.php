<?php
declare(strict_types=1);
use CheryVehicleSDK\{ZhiyunResponses,ZhiyunException,ZhiyunClient};
function normalizedSame(mixed $actual,mixed $expected):bool {
    if(is_array($expected)){if(!is_array($actual)||count($actual)!==count($expected)){return false;}foreach($expected as $key=>$value){if(!array_key_exists($key,$actual)||!normalizedSame($actual[$key],$value)){return false;}}return true;}
    if(is_int($expected)||is_float($expected)){return (is_int($actual)||is_float($actual))&&(float)$actual===(float)$expected;}
    return $actual===$expected;
}
$f=json_decode(file_get_contents(__DIR__.'/zhiyun_response_vectors.json'),true,512,JSON_THROW_ON_ERROR);
foreach($f['state_cases'] as $r){$raw=$r['raw'];check(normalizedSame(ZhiyunResponses::state($raw),$r['expected']),'normalized state '.$r['name']);check($raw===$r['raw'],'raw unchanged');}
foreach($f['receipt_cases'] as $r){check(normalizedSame(ZhiyunResponses::receipt(['status'=>$r['legacy_status'],'result'=>$r['result'],'message'=>$r['message'],'state'=>$r['raw']]),$r['expected']),'normalized receipt');}
$e=ZhiyunResponses::error(new ZhiyunException('service','0838','无操作权限'));check($e['code']==='0838'&&$e['message']==='无操作权限'&&$e['automatic_retry']===false,'normalized error');
$h=new ZhiyunFake([['resultCode'=>'0200','data'=>['vin'=>VIN,'airState'=>'1']]]);$c=new ZhiyunClient(['protocol'=>'zhiyun0300','version'=>1,'device_id'=>'own-device','global_id'=>'fixture'],$h);check($c->normalizedVehicleState(VIN)['air']==='on'&&count($h->calls)===1,'normalized query');
echo "PASS: $count total checks including Zhiyun normalization\n";
