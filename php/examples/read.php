<?php
declare(strict_types=1);
require __DIR__.'/../autoload.php';
use CheryVehicleSDK\{Client,EncryptedFileStore};
try {
 $key=base64_decode(getenv('CHERY_SESSION_KEY')?:'',true);if($key===false){throw new RuntimeException('Invalid base64 session key');}
 $store=new EncryptedFileStore(getenv('CHERY_SESSION_FILE')?:'',$key);$client=new Client(store:$store);
 if(!$client->restore()){throw new RuntimeException('No session: use login first');}
 $vin=getenv('CHERY_VIN')?:null;$cars=$client->vehicles();$state=$client->state($vin);$permissions=$client->permissions($vin);
 echo json_encode(['vehicles'=>count($cars),'state_fields'=>count($state->values),'permission_entries'=>is_array($permissions)?count($permissions):0,'state'=>$state->summary()],JSON_UNESCAPED_UNICODE|JSON_PRETTY_PRINT|JSON_THROW_ON_ERROR).PHP_EOL;
} catch(Throwable $e){fwrite(STDERR,$e->getMessage().PHP_EOL);exit(1);}
