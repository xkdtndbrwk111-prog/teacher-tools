import unittest
from unittest.mock import patch
import p6_lab as p

class FieldTests(unittest.TestCase):
    def test_model_and_address(self):
        self.assertEqual(p.alias("Pixel"),"pixel1")
        self.assertEqual(p.alias("SM-F731N"),"flip5")
        self.assertEqual(p.alias("SM-S931N"),"s25")
        self.assertEqual(p.alias("SM_F731N"),"flip5")
        self.assertEqual(p.alias("SM_S931N"),"s25")
        self.assertIsNone(p.alias("Pixel 8"))
        for addr in ("192.168.1.2","10.1.2.3","172.16.1.2"):self.assertTrue(p.private_ipv4(addr))
        for addr in ("127.0.0.1","0.0.0.0","172.32.1.2","8.8.8.8","localhost"):self.assertFalse(p.private_ipv4(addr))
    def test_exact_devices(self):
        rows=[{"alias":a,"adb_state":"device","_serial":"private-"+a} for a in ("pixel1","flip5","s25")]
        self.assertEqual(len(p.selected(rows)),3)
        self.assertNotIn("_serial",p.public(rows[0]))
        with self.assertRaises(RuntimeError):p.selected(rows[:2])
        with self.assertRaises(RuntimeError):p.selected(rows+rows[:1])
    def test_sample(self):
        with patch.object(p,"safe_shell",side_effect=["mWakefulness=Asleep\nDisplay Power: state=OFF","  level: 70\n  temperature: 301\n  USB powered: true\n  AC powered: false\n status: 2","123.5 1","MemAvailable: 1234 kB"]):
            r=p.read_sample("adb","pixel1","serial")
        self.assertEqual(r["screen"],"OFF");self.assertEqual(r["battery_c"],30.1);self.assertTrue(r["usb_power"]);self.assertEqual(r["uptime_s"],123.5);self.assertEqual(r["mem_available_kib"],1234)
        with patch.object(p,"safe_shell",return_value=None):self.assertFalse(p.read_sample("adb","s25","serial")["ok"])
        with patch.object(p,"safe_shell",side_effect=["unknown",None,None,None]):self.assertEqual(p.read_sample("adb","flip5","serial")["screen"],"UNKNOWN")
if __name__=="__main__":unittest.main()
