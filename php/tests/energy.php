<?php
declare(strict_types=1);
use CheryVehicleSDK\{VehicleEnergy,VehicleState};
$rows=json_decode(file_get_contents(__DIR__.'/energy_vectors.json'),true,512,JSON_THROW_ON_ERROR)['cases'];
foreach($rows as $row){$s=new VehicleState($row['state']);check($s->energy()->toArray()==$row['expected'],'energy '.$row['name']);foreach($row['expected'] as $k=>$v){check($s->summary()[$k]===$v||($v!==null && $s->summary()[$k]==$v),'energy summary '.$row['name']);}check($s->values===$row['state'],'raw energy preserved');}
foreach([NAN,INF,-INF] as $n){check(VehicleEnergy::fromState(['electricitySurplus'=>$n,'electricitymileage'=>$n])->toArray()===['battery_percent'=>null,'electric_range'=>null],'nonfinite energy');}
$s=new VehicleState(['oilSurplus'=>'49','mileageSurplus'=>'621','electricitySurplus'=>'0']);check($s->summary()['fuel_percent']==='49'&&$s->summary()['remaining_range']==='621'&&$s->summary()['battery_percent']===0.0,'fuel compatibility');
echo "PASS: $count total checks including energy\n";
