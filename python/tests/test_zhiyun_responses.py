import copy,json,unittest
from pathlib import Path
from chery_vehicle_sdk import normalize_zhiyun_state,ZhiyunReceipt,ZhiyunError,ZhiyunClient,ZhiyunSession
from test_zhiyun import HTTP
class ZhiyunResponseTests(unittest.TestCase):
    def test_shared_vectors(self):
        fixture=json.loads(Path(__file__).with_name('zhiyun_response_vectors.json').read_text())
        for r in fixture['state_cases']:
            with self.subTest(r['name']):
                raw=copy.deepcopy(r['raw']);self.assertEqual(normalize_zhiyun_state(raw),r['expected']);self.assertEqual(raw,r['raw'])
        for r in fixture['receipt_cases']:
            self.assertEqual(ZhiyunReceipt(r['legacy_status'],r['result'],r['message'],r['raw']).normalized(),r['expected'])
    def test_error_normalization_preserves_server_message(self):
        e=ZhiyunError('service','0838','无操作权限')
        self.assertEqual(e.normalized(),{'schema_version':1,'protocol':'zhiyun0300','status':'error','error_kind':'service','code':'0838','message':'无操作权限','automatic_retry':False})
    def test_normalized_query_and_target_mismatch(self):
        vin='LAAAAAAAAAAAAAAAA';h=HTTP([{'resultCode':'0200','data':{'vin':vin,'airState':'1'}}])
        c=ZhiyunClient(ZhiyunSession('own-device','fixture'),h)
        value=c.normalized_vehicle_state(vin);self.assertEqual(value['air'],'on');self.assertEqual(len(h.calls),1)
        self.assertNotIn('vin',value)
        c=ZhiyunClient(ZhiyunSession('own-device','fixture'),HTTP([{'resultCode':'0200','data':{'vin':'wrong'}}]))
        with self.assertRaises(ZhiyunError):c.normalized_vehicle_state(vin)
    def test_old_receipt_not_normalized_as_success(self):
        from chery_vehicle_sdk import ZhiyunTicket
        vin='LAAAAAAAAAAAAAAAA';t=ZhiyunTicket(vin,'current','1104')
        c=ZhiyunClient(ZhiyunSession('own-device','fixture'),HTTP([{'resultCode':'0200','data':{'vin':vin,'seq':'old','result':'0','msg':'old success'}}]))
        value=c.receipt(t).normalized()
        self.assertEqual(value['status'],'pending');self.assertFalse(value['succeeded']);self.assertEqual(value['message'],'')
