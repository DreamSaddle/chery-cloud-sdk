<?php
declare(strict_types=1);
namespace CheryVehicleSDK;
/** Pure remote/BLE permission evidence, never a hardware or execution assertion. */
final class CheryFeatures {
 private const SPEC='{"sunroof":{"remote":["209"],"stsp_remote":["00714"],"ble":["1130"],"remote_actions":{"open":"20901","vent":"20902","close":"20903"},"ble_actions":{"open":"113001","vent":"113002","close":"113003"},"sdk_platforms":["0","2"]},"electric_tailgate":{"remote":["207"],"stsp_remote":["00717"],"ble":["1127"],"remote_actions":{"open":"20701","close":"20702"},"ble_actions":{},"sdk_platforms":["0","1","2"]},"trunk_unlock":{"remote":["20502"],"stsp_remote":[],"ble":["100902"],"remote_actions":{},"ble_actions":{},"sdk_platforms":[]}}';
 private static function code(mixed $v):?string {if(is_string($v)){return preg_match('/^[0-9]+$/D',$v)?$v:null;}if((is_int($v)||is_float($v))&&is_finite((float)$v)&&$v>=0&&$v<=9007199254740991&&floor($v)==$v){return sprintf('%.0f',$v);}return null;}
 private static function presence(mixed $v):?bool {if(!is_string($v)||strlen($v)>256||preg_match('/[\x00-\x1f\x7f]/',$v))return null;return trim($v)!==''&&trim($v)!=='0';}
 private static function either(?bool $a,?bool $b):?bool{return $a===true||$b===true?true:($a===false&&$b===false?false:null);}
 public static function profile(array $vehicle,mixed $permissions=null):array {
  $spec=json_decode(self::SPEC,true,512,JSON_THROW_ON_ERROR);$p=self::code($vehicle['platform']??null);if(!in_array($p,['0','1','2'],true))$p=null;$stsp=$p==='2';$rows=$stsp?(is_array($permissions)?($permissions['funs']??null):null):$permissions;
  $valid=$p!==null&&is_array($rows)&&array_is_list($rows)&&count($rows)>0&&count($rows)<=4096;$ids=[];
  if($valid)foreach($rows as $row){$c=is_array($row)?($row[$stsp?'cmdCode':'id']??null):null;$c=$stsp?(is_string($c)&&preg_match('/^[A-Za-z0-9]+$/D',$c)?$c:null):self::code($c);if($c===null||in_array($c,$ids,true)){$valid=false;break;}$ids[]=$c;}
  $listed=static function(array $codes,bool $available=true)use($valid,$ids):?bool{if(!$valid||!$available||!$codes)return null;foreach($codes as $c)if(in_array($c,$ids,true))return true;return false;};$features=[];
  foreach($spec as $name=>$s){$rc=$stsp?$s['stsp_remote']:$s['remote'];$bc=$stsp?[]:$s['ble'];$remote=$listed($rc);$ble=$listed($bc,!$stsp);$ra=[];$ba=[];foreach($s['remote_actions'] as $k=>$v)$ra[$k]=$listed([$v],!$stsp);foreach($s['ble_actions'] as $k=>$v)$ba[$k]=$listed([$v],!$stsp);
   $features[$name]=['remote_permission_codes'=>$rc,'ble_permission_codes'=>$bc,'remote_listed'=>$remote,'ble_listed'=>$ble,'any_channel_listed'=>self::either($remote,$ble),'remote_actions'=>$ra?:new \stdClass(),'ble_actions'=>$ba?:new \stdClass(),'remote_sdk_supported'=>$p===null?null:in_array($p,$s['sdk_platforms'],true),'ble_sdk_supported'=>false,'hardware'=>null,'executable'=>null];}
  $kind=self::code($vehicle['sunroofType']??null);$dk=self::code($vehicle['dkType']??null);$address=self::presence($vehicle['bleMac']??null);$version=self::code($vehicle['dkVersion']??null);
  return ['schema_version'=>1,'platform'=>$p,'permission_source'=>$valid?($stsp?'stsp_funs':'id_list'):'unknown','permissions_valid'=>$valid,'features'=>$features,'vehicle_configuration'=>['sunroof_type'=>$kind,'sunroof_kind'=>match($kind){'0'=>'electric','1'=>'panoramic',default=>'unknown'},'bluetooth_key'=>['dk_type'=>$dk,'dk_version'=>$version,'address_present'=>$address,'host_present'=>self::presence($vehicle['hostName']??null),'configuration_present'=>self::either($dk===null?null:$dk!=='0',$address),'hardware'=>null,'account_authorized'=>null,'device_registered'=>null,'key_active'=>null,'protocol_lookup_ready'=>false]]];
 }
}
