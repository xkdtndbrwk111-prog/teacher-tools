import unittest
from provision_pair_local import combine, unique, Invalid, ENDPOINT
class Combine(unittest.TestCase):
    def test_scoped_inputs(self):
        pair={"forward":"127.0.0.1:50000","host":"192.168.1.2:28864","pin":"a"*64,"boardId":"b"*48,"token":"c"*64}
        probe={"endpoint":ENDPOINT,"publishable":"sb_publishable_synthetic","session":"d"*48,"boardJwt":"a.b.c","p5Jwt":"d.e.f","outsiderJwt":"do-not-copy","wrongSessionJwt":"do-not-copy"}
        adb={"adbPid":123,"adbPort":5037,"adbPath":r"C:\sdk\adb.exe","adbPin":"e"*64,"serial":"SYNTHETIC"}
        q=combine(pair,probe,adb,"class-a","시험 학급")
        self.assertEqual(q["credential"]["endpoint"],pair["host"])
        self.assertEqual(q["credential"]["token"],pair["token"])
        self.assertEqual(q["relay"]["p5Jwt"],probe["p5Jwt"])
        self.assertNotIn("forward",str(q))
        self.assertNotIn("do-not-copy",str(q))
        for bad in [dict(probe,boot="manual"),dict(probe,p5Jwt=probe["boardJwt"]),dict(probe,endpoint="https://other.invalid")]:
            with self.assertRaises(Invalid):combine(pair,bad,adb,"class-a","시험")
        with self.assertRaises(Invalid):combine(pair,probe,dict(adb,adbPid=True),"class-a","시험")
        with self.assertRaises(Invalid):unique([("x",1),("x",2)])
if __name__=="__main__":unittest.main()
