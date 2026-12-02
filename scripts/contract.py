#!/usr/bin/env python3
"""PDM 交付契约校验。

零第三方依赖：有 PyYAML 就用，没有则用内置 YAML 子集解析器（仓库内的 delivery.yaml
只使用该子集：注释、缩进块、key: value、块状列表）。

用法：
  python3 scripts/contract.py check     # 通过则打印 CONTRACT_OK
  python3 scripts/contract.py paths     # 列出契约要求的路径
"""

from __future__ import annotations

import os
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
MANIFEST = os.path.join(ROOT, "delivery.yaml")

CANONICAL_NODES = [
    "preflight", "spec", "backend", "frontend", "ai",
    "test", "review", "accept", "deploy", "publish", "package", "deliver",
]


def _scalar(text: str):
    v = text.strip()
    if len(v) >= 2 and v[0] == v[-1] and v[0] in ("'", '"'):
        return v[1:-1]
    low = v.lower()
    if low in ("true", "false"):
        return low == "true"
    if low in ("null", "~", ""):
        return None
    if v.lstrip("-").isdigit():
        return int(v)
    return v


def simple_yaml(text: str) -> dict:
    """解析 delivery.yaml 使用的 YAML 子集。"""
    root: dict = {}
    stack = [(-1, root)]
    lines = text.splitlines()
    i = 0
    while i < len(lines):
        raw = lines[i]
        i += 1
        if not raw.strip() or raw.lstrip().startswith("#"):
            continue
        indent = len(raw) - len(raw.lstrip(" "))
        s = raw.strip()
        while stack and indent <= stack[-1][0]:
            stack.pop()
        parent = stack[-1][1]
        if s.startswith("- "):
            if isinstance(parent, list):
                parent.append(_scalar(s[2:]))
            continue
        if ":" not in s:
            continue
        key, _, val = s.partition(":")
        key = key.strip()
        val = val.strip()
        if val:
            parent[key] = _scalar(val)
            continue
        # 子块：看下一有效行是不是列表项
        child: object = {}
        for j in range(i, len(lines)):
            nxt = lines[j]
            if not nxt.strip() or nxt.lstrip().startswith("#"):
                continue
            child = [] if nxt.strip().startswith("- ") else {}
            break
        parent[key] = child
        stack.append((indent, child))
    return root


def load_manifest() -> dict:
    with open(MANIFEST, encoding="utf-8") as fh:
        text = fh.read()
    try:
        import yaml  # type: ignore
        return yaml.safe_load(text) or {}
    except ImportError:
        return simple_yaml(text)


def expected_paths(cfg: dict) -> list[str]:
    contract = cfg.get("contract") or {}
    paths: list[str] = []
    paths += list(contract.get("requiredPaths") or [])
    paths += list(contract.get("scripts") or [])
    return paths


def phase_docs(cfg: dict) -> list[tuple[str, str]]:
    out = []
    for pid, meta in (cfg.get("phases") or {}).items():
        if isinstance(meta, dict):
            out.append((str(pid), str(meta.get("doc") or "")))
    return out


def cmd_check() -> int:
    errors: list[str] = []
    warnings: list[str] = []

    if not os.path.isfile(MANIFEST):
        print("FAIL: delivery.yaml 缺失", file=sys.stderr)
        return 1

    cfg = load_manifest()
    if not isinstance(cfg, dict) or not cfg:
        print("FAIL: delivery.yaml 解析结果为空", file=sys.stderr)
        return 1

    version = str(cfg.get("version", ""))
    if version != "1":
        errors.append(f"version 应为 1，实际 {version!r}")

    repo = cfg.get("repository") or {}
    if str(repo.get("defaultBranch", "")) != "main":
        errors.append("repository.defaultBranch 必须为 main")

    paths = expected_paths(cfg)
    if not paths:
        errors.append("contract.requiredPaths / contract.scripts 为空，契约无约束力")

    missing = [p for p in paths if not os.path.isfile(os.path.join(ROOT, p))]
    if missing:
        errors.append("缺失契约文件: " + ", ".join(missing))

    empty = [
        p for p in paths
        if os.path.isfile(os.path.join(ROOT, p))
        and os.path.getsize(os.path.join(ROOT, p)) == 0
    ]
    if empty:
        errors.append("契约文件为空: " + ", ".join(empty))

    docs = phase_docs(cfg)
    if len(docs) != 4:
        errors.append(f"phases 应恰好 4 个，实际 {len(docs)}")
    for pid, doc in docs:
        if not doc:
            errors.append(f"阶段 {pid} 未声明 doc")
        elif not os.path.isfile(os.path.join(ROOT, doc)):
            errors.append(f"阶段 {pid} 的文档缺失: {doc}")

    sop = cfg.get("sop") or {}
    nodes = list(sop.get("nodes") or [])
    if not nodes:
        errors.append("sop.nodes 为空")
    elif nodes != CANONICAL_NODES:
        if sorted(nodes) == sorted(CANONICAL_NODES):
            warnings.append("sop.nodes 与标准 SOP 顺序不一致（仅告警）")
        else:
            errors.append("sop.nodes 与 pdm-standard-delivery 不一致: " + ", ".join(map(str, nodes)))

    for w in warnings:
        print(f"WARN: {w}")

    if errors:
        print("CONTRACT_FAILED")
        for e in errors:
            print(f"  - {e}")
        return 1

    print(f"checked_files={len(paths)} phases={len(docs)} sop_nodes={len(nodes)}")
    print("CONTRACT_OK")
    return 0


def cmd_paths() -> int:
    if not os.path.isfile(MANIFEST):
        print("delivery.yaml 缺失", file=sys.stderr)
        return 1
    for p in expected_paths(load_manifest()):
        print(p)
    return 0


def main(argv: list[str]) -> int:
    cmd = argv[1] if len(argv) > 1 else "check"
    if cmd == "check":
        return cmd_check()
    if cmd == "paths":
        return cmd_paths()
    print(f"unknown command: {cmd}", file=sys.stderr)
    return 2


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
