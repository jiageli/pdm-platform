# P2 证据索引（EVIDENCE-INDEX）

- 生成时间：2026-12-06T19:27:32Z
- 镜像 digest：`sha256:c725b281050a9228eab8144a5dc274baaf2ee5d1d3a0d1b720dc306792e7772c`
- 执行人：test-agent（D-13 必须由非实现者另填）
- 分支：p2-platform-integration-release-01010000
- 提交：3a36568

## 当前有效证据

| 文件 | bytes | sha256 | result |
|---|---|---|---|
| `backup/SHA256SUMS` | 94 | `854d1b5923a5e1ce678c57f220426623e66a566ef76f18d1adfee6ae55b3d524` | PRESENT |
| `backup/backup-20261206T172735Z.log` | 390 | `9d0dc060ed7b97652026e98a69db00bcba37133de299414d01abaf6b2ed3e096` | PRESENT |
| `backup/manifest.json` | 576 | `f447c3c42f6e4a03db7a0d0c950466e35562c345d7c65c1b41d305bcdc91aec8` | PRESENT |
| `backup/pdm-20261206T172735Z.sql.gz` | 33661 | `66edfe274fcb1ea612b1fa1b3efd4cee919f0fb266269ed86dadce90ea120ca4` | PRESENT |
| `d01.json` | 392 | `5ebe868f3cb413496b3f98f7d2439530b16c2cf595e9d786443359da64a93bdd` | PASS |
| `d02.json` | 357 | `ef5291d725541dc3a7680281b04419c2f7d1dc2454abe310e943886d20c9eb99` | PASS |
| `d03.json` | 351 | `95e56c7935f578720671c714a7ed03a318cf3c2ba2d5b1b0cd2e11bea947104a` | PASS |
| `d04.json` | 338 | `78c276277000df784e23536fdd3c233439bfe8aba916f1de245d7aec8307ef0e` | PASS |
| `d05.json` | 375 | `850d253ced8551d13e650bc263fbe266d5d7e001a26ab89690c3eb0ae9f459d7` | PASS |
| `d06.json` | 415 | `af54273957d2ae36316cdd68c855861bf29ed9983c062f3c24dccf63e75bae08` | PASS |
| `d07-environment.txt` | 1959 | `4258f5877bfdf02fcf4315afae3f06646672257b655f0a32255716de12072eee` | PRESENT（D-07 辅助证据，结果以 d07-loadtest.json 为准） |
| `d07-loadgen-stdout.txt` | 440 | `ef7c514c11ae8db82ee051207c24351667da05cc734de6568c40397c88eb326a` | PRESENT（D-07 辅助证据，结果以 d07-loadtest.json 为准） |
| `d07-loadtest.json` | 1030 | `3b25e5efa53bcc87fb07de65745dae788bb7b29989f6533924987f9c0b61b7dd` | PASS |
| `d07-rowcount.txt` | 356 | `6c4daf97dd455eb2f990bb0e91c570dab25645bc32fd2425caf15d675b926da2` | PRESENT（主证据 exit=0） |
| `d08-backup.txt` | 390 | `9d0dc060ed7b97652026e98a69db00bcba37133de299414d01abaf6b2ed3e096` | PASS |
| `d09-restore.txt` | 974 | `f284402a277ac720cc9c1f052b8ca4eddc0ccd3bff730ca6f0f85c2c1f1cd2ff` | PASS |
| `d10-compose-ps.txt` | 816 | `2628ab4615f2cd38a89f1d6ae8224e7c26a9847f082e652316d526469d85bbed` | PRESENT（主证据 exit=0） |
| `d10-deploy.txt` | 8509 | `ec874b57969ede1919f7604533d4baee7baaea22a5783030bd07672ccdc0c504` | PASS |
| `d11-deploy.txt` | 9528 | `d2adaadf3aea7d51c44496813eb03bdd89e8ecdc81dc375f8031d0c2f56dfd09` | PASS |
| `d11-rollback.log` | 988 | `40398563887e42d1722f5ed32d848b23a175a499e2f89ed6a16379d5058daee5` | PASS |
| `d12-negative.txt` | 1015 | `26853a529f38adb411699076393e7e7e6a6ed94027d6dfd03ec9727bb612e148` | PASS |
| `d12-security-scan.json` | 1259 | `0f12f3b30717b8094f2e491f435bb106bef36c445bf244dfecc7b6eca26b2d45` | PASS |
| `d13-runbook-drill.md` | 3049 | `c35a0152cc63e33ef056b3da3bb84f3011113b352437f4c28aca4fb3ae4e2860` | PASS |
| `d13.json` | 512 | `8ce127a5a885f89c61bbbb8d32e111d26b018c0ec3451a648c644efffbb9aaaa` | PASS |
| `d14-test-report.txt` | 2938 | `7b865c306b7711146a288f6b6b44c1975fc54a23863e185511e57ffaa0697826` | GATE（由 SOP 门禁判定，脚本不写 d14.exit） |
| `d15.json` | 445 | `40cc59e455415686317f5da52f8914b326ff435a897c8d5d939ebed617019aa4` | PASS |
| `deploy-state.json` | 1006 | `d636bef35479a448d7eae02fca07a1ef364271cc7017da7e93487823e725c0e1` | PRESENT |
| `image-digest.txt` | 72 | `47e518bcfc747e3f5ca5b460f4bdfde9f12947be2f551d852d54064b1641729b` | PRESENT |
| `restore-20261206T172735Z.log` | 974 | `f284402a277ac720cc9c1f052b8ca4eddc0ccd3bff730ca6f0f85c2c1f1cd2ff` | PRESENT |

## 作废/被替代证据

无。历史 FAIL 证据一旦产生必须移入 `superseded/` 并在首行写 `VOID`，禁止与当前 PASS 并存。

## 口径

- 每条证据须带 `imageDigest`；与本次最终镜像不一致的证据不得复用。
- 结论只认命令退出码 + 证据文件；未执行/未验证一律写明，不写成通过。
- D-14 由 SOP 门禁判定；本索引不把缺失 exit 的 d14-test-report 标 PASS。
- 明文 token/密钥不得进入本目录；D-15 只记录哈希与计数。
