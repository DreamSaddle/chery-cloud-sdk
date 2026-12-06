<?php
declare(strict_types=1);
namespace CheryVehicleSDK;
final class ControlCatalog {
 public static function definitions(): array {return json_decode(file_get_contents(__DIR__.'/control_catalog.json'),true,512,JSON_THROW_ON_ERROR)['controls'];}
 public static function prepare(string $action,array $params): array {
  $spec=self::definitions()[$action]??null;if($spec===null){throw new SdkException('Unknown control');}
  foreach($params as $k=>$v){if(!array_key_exists($k,$spec['fields'])){throw new SdkException('Unknown or reserved control field');}}
  foreach($spec['constants'] as $k=>$v){if(array_key_exists($k,$params)&&$params[$k]!==$v){throw new SdkException('Fixed protocol field cannot be overridden');}$params[$k]=$v;}
  foreach($spec['branches']??[] as $trigger=>$allowed){if(isset($params[$trigger])){foreach($params as $k=>$v){if($v!==null&&!in_array($k,$allowed,true)){throw new SdkException('Incompatible control parameter branches');}}}}
  return self::object($params,$spec['fields']);
 }
 private static function object(array $input,array $fields): array {
  foreach($input as $k=>$v){if(!array_key_exists($k,$fields)){throw new SdkException('Unknown or reserved control field');}}
  $out=[];
  foreach($fields as $k=>$f){$v=$input[$k]??$f['default']??null;
   if($v===null){if($f['required']){throw new SdkException('Missing control field: '.$k);}continue;}
   $out[$k]=self::value($v,$f);
  }
  return $out;
 }
 private static function value(mixed $v,array $f): mixed {
  if(isset($f['enum'])&&!in_array((string)$v,$f['enum'],true)){throw new SdkException('Invalid control enum');}
  switch($f['type']){
   case 'string':if(is_string($v)){return $v;}break;
   case 'integer':if(is_int($v)){return $v;}break;
   case 'object':if(is_array($v)){return (object)self::object($v,$f['fields']??[]);}if(is_object($v)){return (object)self::object((array)$v,$f['fields']??[]);}break;
   case 'array':if(is_array($v)&&array_is_list($v)){return isset($f['items'])?array_map(fn($i)=>self::value($i,$f['items']),$v):$v;}break;
  }
  throw new SdkException('Invalid control field type');
 }
}
