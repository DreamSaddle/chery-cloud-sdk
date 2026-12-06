<?php
declare(strict_types=1);
require __DIR__.'/../autoload.php';
use CheryVehicleSDK\EncryptedFileStore;
$path=getenv('CHERY_INTEROP_FILE');if(!$path){throw new RuntimeException('Test file path required');}
$s=new EncryptedFileStore($path,str_repeat("\0",32));
if(($s->load()['app']['accessToken']??null)!=='synthetic'){throw new RuntimeException('Go cache unreadable');}
$s->save(['version'=>1,'app'=>['accessToken'=>'synthetic']]);
echo "PHP read Go cache and wrote PHP cache\n";
