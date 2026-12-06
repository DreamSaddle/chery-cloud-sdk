import json,unittest
from pathlib import Path
from unittest.mock import patch
from chery_vehicle_sdk import CheryClient,stsp_feature_command
from chery_vehicle_sdk.stsp_features import MANIFEST
class STSPFeatureTests(unittest.TestCase):
    def test_shared_vectors(self):
        fixture=json.loads(Path(__file__).with_name('stsp_feature_vectors.json').read_text())
        self.assertEqual(set(MANIFEST['features']),{c['feature'] for c in fixture['valid']})
        for c in fixture['valid']:
            with self.subTest(feature=c['feature'],params=c['params']):self.assertEqual(stsp_feature_command(c['feature'],c['params']),c['command'])
        for c in fixture['invalid']:
            with self.subTest(feature=c['feature'],params=c['params']),self.assertRaises((ValueError,TypeError,KeyError)):stsp_feature_command(c['feature'],c['params'])
    def test_submit_only_validated_command(self):
        client=object.__new__(CheryClient)
        with patch.object(client,'submit_stsp_experimental',return_value='ticket') as send:
            self.assertEqual(client.submit_stsp_feature('synthetic-vin','charge_limit',{'soc':80}),'ticket')
            self.assertEqual(send.call_count,1)
            with self.assertRaises(ValueError):client.submit_stsp_feature('synthetic-vin','charge_limit',{'soc':101})
            self.assertEqual(send.call_count,1)
