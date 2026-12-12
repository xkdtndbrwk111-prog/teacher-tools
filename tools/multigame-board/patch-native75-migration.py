"""Inject migration proof only into pinned Windows launcher, never a product build."""
from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text(encoding="utf-8-sig")
snippet=Path(__file__).with_name("native75-migration-test.cs").read_text(encoding="utf-8")
anchor=" [STAThread] static int Main(string[] args){"
assert src.count(anchor)==1
src=src.replace(anchor,snippet+"\n"+anchor+"\n#if HOJA_NATIVE_MIGRATION_TEST\n  if(args.Length>0&&args[0]==\"--ci-native-migration\")return CiNativeMigration(args);\n#endif\n")
Path(sys.argv[2]).write_text(src,encoding="utf-8")
