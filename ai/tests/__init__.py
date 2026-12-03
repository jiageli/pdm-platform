"""测试包初始化。

门禁可能用系统 python3 直接跑测试（不激活 ai/.venv），此时 fastapi / httpx /
pytest 会 ImportError。这里在检测到仓库内的 .venv 时，自动把它挂到 sys.path，
让测试套件在“激活”和“未激活” venv 两种方式下都能跑。
"""

import glob
import os
import sys

_HERE = os.path.dirname(os.path.abspath(__file__))
_AI_ROOT = os.path.dirname(_HERE)
_VENV = os.path.join(_AI_ROOT, ".venv")

for _site in sorted(glob.glob(os.path.join(_VENV, "lib", "python3*", "site-packages"))):
    if os.path.isdir(_site) and _site not in sys.path:
        sys.path.insert(0, _site)
