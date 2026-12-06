# P2 证据索引（EVIDENCE-INDEX）

- 生成时间：2026-12-06T09:55:01Z
- 镜像 digest：`sha256:f784f9615bfb1e09b06970889772f432a23cd383f611efe5d0231b3f750afaf3`
- 执行人：backend-implementer（D-13 必须由非实现者另填）
- 分支：p2-integration-release-12060503
- 提交：fbabac8

## 当前有效证据

| 文件 | bytes | sha256 | result |
|---|---|---|---|
| `backup/SHA256SUMS` | 94 | `afafcfc8033f7adc3b64f580b308b1cf71c3cc52572dd478f4394a0c232788c1` | PASS |
| `backup/backup-20261206T094619Z.log` | 370 | `493b4bb65e572960db4e1ee24d2443142f4b6681bca800550ddaa12a2f67d6c7` | PASS |
| `backup/manifest.json` | 586 | `5bd44e954d89963f5046969e7f18f3cc9ea5eb95b4018dd02d074e34b2dd832a` | PASS |
| `backup/pdm-20261206T094619Z.sql.gz` | 68383530 | `65a53f90748c0ed0d0661b049e315238d37e68e478f2fd5c3bb539bb1ed1795d` | PASS |
| `d01.json` | 391 | `af158b4632038236520eb0213a77ca0b9b65566add1ae820ab51c81e591cb226` | PASS |
| `d02.json` | 357 | `9e7f56c3a9f4694bc3614b6c165277228d69452c7103952ae6717687aee5b4bf` | PASS |
| `d03.json` | 350 | `d6b9d7d3faff563bc22e3f8c8d9608c4a0421f9c7a5f1fcadde8a64ff490a80c` | PASS |
| `d04.json` | 337 | `55e9c50bc5b73f5f65eb8120c567b0014c73d10d1290e6c3837179787f9239b9` | PASS |
| `d05.json` | 374 | `5c04edcc37a7fa069d0ad9f6817ab4c201ab884a2b2b3f3f791490501f9bd6c8` | PASS |
| `d06.json` | 414 | `cccf39456694a651b3971b9468d3c436c9d2a25ed937c0f9d0c628c982dc2ac1` | PASS |
| `d07-environment.txt` | 1050 | `013ef568c0b464d9be3c8e4a4391bef270e4a2b82e820acd6e7ed70c5189c22d` | PASS |
| `d07-loadgen-stdout.txt` | 441 | `70938f701235fdb4411ca7431aad037098fb320de638b1b43faffa23656bc58b` | PASS |
| `d07-loadtest.json` | 870 | `9866e89eae28b092cd3d6b7d2e1d043598afae7be8c69c409f1bccb48c90c10e` | PASS |
| `d07-rowcount.txt` | 356 | `4c896262f7d99bed77ea7338c455a760911e5fc9005f66174534741ac45c1026` | PASS |
| `d08-backup.txt` | 370 | `493b4bb65e572960db4e1ee24d2443142f4b6681bca800550ddaa12a2f67d6c7` | PASS |
| `d09-restore.txt` | 994 | `123620d6cabc204008cb630ea2a8af4e16c6a6b056f8ba278589cf426f40a32d` | PASS |
| `d12-negative.txt` | 461 | `6201cf0f1b71818645a72d56ce793c2db7d8be59681af136ee2ed948abab0b9e` | PASS |
| `d12-security-scan.json` | 668 | `9c30fc07d79b65da4b31be4f9db991ea665bb6f0674f9f5cabe9e9854061ef64` | PASS |
| `d14-test-report.txt` | 2334 | `367f97c70fb61e8492dcc8d26aac433f3bba2ff3a482b7a14552869541ce94ce` | PASS |
| `d15.json` | 444 | `1f68ac443e1814a24ef536b4e8360e7b17c96ce5f2fc7552d236db6cb3098bcf` | PASS |
| `restore-20261206T071710Z.log` | 974 | `f6c22990bb74b20e07572f929bdf0e6e5d978d3670dd332ccadee51170834739` | PASS |
| `restore-20261206T081255Z.log` | 712 | `35dc2661a1f58a20af49625e2850461605cd6d23f4bd47f24647ed78f627a389` | PASS |
| `restore-20261206T081752Z.log` | 994 | `34a06cbfbd6af67817e96e813783a7b257ee94408e8c49e5dc80fe2b0c216e9a` | PASS |
| `restore-20261206T094328Z.log` | 712 | `6637357822328c89420568f6becd529fe7a9f03afc34b9352db784cef8db7c4b` | PASS |
| `restore-20261206T094708Z.log` | 994 | `123620d6cabc204008cb630ea2a8af4e16c6a6b056f8ba278589cf426f40a32d` | PASS |

## 作废/被替代证据

无。历史 FAIL 证据一旦产生必须移入 `superseded/` 并在首行写 `VOID`，禁止与当前 PASS 并存。

## 口径

- 每条证据须带 `imageDigest`；与本次最终镜像不一致的证据不得复用。
- 结论只认命令退出码 + 证据文件；未执行/未验证一律写明，不写成通过。
- 明文 token/密钥不得进入本目录；D-15 只记录哈希与计数。
