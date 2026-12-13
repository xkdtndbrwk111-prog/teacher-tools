"""Run a pinned script read as UTF-8 text (Python 3.9 on macOS mis-tokenizes its long lines)."""
import os, sys
f = sys.argv[1]
sys.argv = sys.argv[1:]
sys.path.insert(0, os.path.dirname(os.path.abspath(f)))
exec(compile(open(f, encoding="utf-8").read(), f, "exec"), {"__name__": "__main__", "__file__": f})
