<?php
use CheryVehicleSDK\{STSPFeatures,SdkException};
$featureVectors=json_decode(file_get_contents(__DIR__.'/stsp_feature_vectors.json'),true,512,JSON_THROW_ON_ERROR);
foreach($featureVectors['valid'] as $c){check(STSPFeatures::command($c['feature'],$c['params'])==$c['command'],'STSP feature golden '.$c['feature']);}
foreach($featureVectors['invalid'] as $c){try{STSPFeatures::command($c['feature'],$c['params']);check(false,'accepted '.$c['feature']);}catch(SdkException){check(true,'rejected STSP feature');}}
echo "PASS: $count checks including STSP features\n";
