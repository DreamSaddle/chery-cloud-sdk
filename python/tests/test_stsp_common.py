import json, unittest
from pathlib import Path
from chery_vehicle_sdk.stsp import command
from chery_vehicle_sdk import stsp_controls, vehicle_profile

class STSPCommonTests(unittest.TestCase):
    def test_shared_contract(self):
        f=json.loads(Path(__file__).with_name('stsp_common_vectors.json').read_text())
        for c in f['controls']:self.assertEqual(command(c['action'],c['params']),c['command'])
        for c in f['invalid']:
            with self.assertRaises(Exception):command(c['action'],c['params'])
        for i,body in enumerate(f['capabilities']):
            view=stsp_controls(body)['controls']
            self.assertIs(view['lock']['service_listed'], True if i==0 else None)
            self.assertIs(view['air']['service_listed'], False if i==0 else None)
            self.assertIs(view['sunroof']['service_listed'],False if i==0 else None)
            for v in view.values():
                self.assertIsNone(v['account_authorized']);self.assertIsNone(v['hardware']);self.assertIsNone(v['executable'])

    def test_profile_recognizes_funs_not_legacy_ids(self):
        p=vehicle_profile({'platform':2},'chery',{'funs':[{'cmdCode':'00717'}]})
        self.assertIs(p['electric_tailgate_control_listed'],True)
        self.assertIsNone(p['electric_tailgate_open_authorized'])
        p=vehicle_profile({'platform':2},'chery',[{'id':'20701'}])
        self.assertIsNone(p['electric_tailgate_open_authorized'])
