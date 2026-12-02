#!/usr/bin/env bash
# 推送工作分支并按需开 PR。默认 dry-run，绝不直接推 main。
set -eu

ROOT=$(git rev-parse --show-toplevel 2>/dev/null || pwd)
cd "$ROOT"

BRANCH=$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "")
if [ -z "$BRANCH" ] || [ "$BRANCH" = "HEAD" ]; then
  echo "publish: 当前不在有效分支上（unborn HEAD），先提交再发布" >&2
  exit 1
fi
if [ "$BRANCH" = "main" ]; then
  echo "publish: 拒绝直接推送 main（约定只推 loopforge/* 工作分支）" >&2
  exit 1
fi

if [ "${PDM_PUSH:-0}" != "1" ]; then
  echo "publish: dry-run（设置 PDM_PUSH=1 才会真正 push）"
  echo "  branch = $BRANCH"
  git --no-pager log --oneline -3 || true
  exit 0
fi

git push -u origin "$BRANCH"
echo "publish: 已推送 $BRANCH"

if [ "${PDM_PR:-0}" = "1" ] && command -v gh >/dev/null 2>&1; then
  gh pr create --fill --base main --head "$BRANCH" || echo "publish: 开 PR 失败，请手动处理" >&2
fi
