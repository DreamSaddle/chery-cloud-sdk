import copy,json,unittest
from pathlib import Path
from chery_vehicle_sdk import vehicle_profile,zhiyun_permission,chery_permission_listed,ZhiyunClient,ZhiyunSession,ZhiyunError
from test_zhiyun import HTTP
VIN='LAAAAAAAAAAAAAAAA'
class CapabilityTests(unittest.TestCase):
    def test_shared_vectors(self):
        f=json.loads(Path(__file__).with_name('vehicle_capability_vectors.json').read_text())
        for row in f['path_cases']:self.assertIs(zhiyun_permission(row['body'],row['path']),row['expected'])
        for row in f['listed_cases']:self.assertIs(chery_permission_listed(row['body'],row['id']),row['expected'])
        for row in f['profile_cases']:
            before=copy.deepcopy(row)
            self.assertEqual(vehicle_profile(row['vehicle'],row['protocol'],row['permissions']),row['expected'])
            self.assertEqual(row,before)
    def test_invalid_queries(self):
        for path in [[],[''],[' '],['1']*9,[None]]:
            with self.assertRaises(ValueError):zhiyun_permission({},path)
        with self.assertRaises(ValueError):vehicle_profile({},'guess')
    def test_permissions_use_972_and_vehicle_metadata_only(self):
        for metadata,flag in [({},None),({'isBluetoothAuth':'1'},'1'),({'isBluetoothAuth':0},'0'),({'isBluetoothAuth':False},None),({'isBluetoothAuth':'unknown'},None)]:
            body={'authoriy':{'children':[]}}
            h=HTTP([{'resultCode':'0200','data':{'vehicleList':[{'vin':VIN,**metadata}]}},{'resultCode':'0200','data':body}])
            c=ZhiyunClient(ZhiyunSession('own-device','fixture'),h)
            self.assertEqual(c.permissions(VIN),body)
            self.assertEqual([r[1]['json']['serviceType'] for r in h.calls],['900','972'])
            data=h.calls[1][1]['json']['data'];self.assertEqual(data['vin'],VIN)
            if flag is None:self.assertNotIn('isBluetoothAuth',data)
            else:self.assertEqual(data['isBluetoothAuth'],flag)
    def test_permissions_rejection_no_retry_and_no_write(self):
        h=HTTP([]);c=ZhiyunClient(ZhiyunSession('own-device','fixture'),h)
        with self.assertRaises(ZhiyunError):c.permissions('')
        self.assertEqual(len(h.calls),0)
        h=HTTP([{'resultCode':'0200','data':{'vehicleList':[{'vin':VIN}]}},{'resultCode':'0406','resultMsg':'relogin'}]);c=ZhiyunClient(ZhiyunSession('own-device','fixture'),h)
        with self.assertRaises(ZhiyunError) as e:c.permissions(VIN)
        self.assertEqual(e.exception.code,'0406');self.assertEqual(len(h.calls),2)
        h=HTTP([{'resultCode':'0200','data':{'vehicleList':[]}}]);c=ZhiyunClient(ZhiyunSession('own-device','fixture'),h)
        with self.assertRaises(ZhiyunError):c.permissions(VIN)
        self.assertEqual(len(h.calls),1)
    def test_permission_data_shape(self):
        for malformed in [None,[],False,'{}']:
            h=HTTP([{'resultCode':'0200','data':{'vehicleList':[{'vin':VIN}]}},{'resultCode':'0200','data':malformed}]);c=ZhiyunClient(ZhiyunSession('own-device','fixture'),h)
            with self.assertRaises(ZhiyunError) as e:c.permissions(VIN)
            self.assertEqual(e.exception.kind,'protocol')
