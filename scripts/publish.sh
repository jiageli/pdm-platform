#!/usr/bin/env bash
# 推送工作分支并按需开 PR。默认 dry-run，绝不直接推 main。
# 网络到 github.com 偶发中断，所以 push 做多轮退避重试。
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

ATTEMPTS=${PDM_PUSH_ATTEMPTS:-6}
DELAY=${PDM_PUSH_DELAY:-5}

if [ -f .gitignore ]; then
  for p in logs/ .run/ bin/ dist/; do grep -qxF "$p" .gitignore || echo "$p" >> .gitignore; done
else
  printf 'logs/\n.run/\nbin/\ndist/\n' > .gitignore
fi

if ! git diff --quiet || ! git diff --cached --quiet; then
  git add -A || true
  git -c user.name='PDM Loop' -c user.email='pdm-loop@local' \
      commit -m "chore(pdm): delivery $(date +%Y%m%d-%H%M)" || true
fi
echo "publish: HEAD = $(git rev-parse --short HEAD)"

i=1
while [ "$i" -le "$ATTEMPTS" ]; do
  echo "publish: push 第 $i/$ATTEMPTS 次"
  if timeout 180 git push -u origin "$BRANCH" 2>&1; then
    echo "publish: PASS（origin/$BRANCH，第 $i 次成功）"
    if [ "${PDM_PR:-0}" = "1" ] && command -v gh >/dev/null 2>&1; then
      gh pr create --fill --base main --head "$BRANCH" || echo "publish: 开 PR 失败，请手动处理" >&2
    fi
    exit 0
  fi
  if [ "$i" -lt "$ATTEMPTS" ]; then
    sleep "$DELAY"
    DELAY=$((DELAY * 2))
  fi
  i=$((i + 1))
done

echo "publish: FAILED（$ATTEMPTS 次均未推成功）" >&2
exit 1
