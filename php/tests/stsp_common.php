<?php
use CheryVehicleSDK\{STSP,VehicleCapabilities,SdkException};
$f=json_decode(file_get_contents(__DIR__.'/stsp_common_vectors.json'),true,512,JSON_THROW_ON_ERROR);
foreach($f['controls'] as $c){check(STSP::command($c['action'],$c['params'])===$c['command'],'STSP common wire');}
foreach($f['invalid'] as $c){try{STSP::command($c['action'],$c['params']);check(false,'invalid STSP accepted');}catch(SdkException){check(true,'invalid rejected');}}
foreach($f['capabilities'] as $i=>$body){$view=VehicleCapabilities::stspControls($body)['controls'];check($view['lock']['service_listed']===($i===0?true:null),'STSP listed');check($view['air']['service_listed']===($i===0?false:null),'STSP missing');check($view['sunroof']['service_listed']===($i===0?false:null),'STSP sunroof mapping');foreach($view as $v){check($v['account_authorized']===null&&$v['hardware']===null&&$v['executable']===null,'no false authority');}}

$p=VehicleCapabilities::profile(['platform'=>2],'chery',['funs'=>[['cmdCode'=>'00717']]]);check($p['electric_tailgate_control_listed']===true&&$p['electric_tailgate_open_authorized']===null,'STSP profile no inferred grant');
