# Solo Fleet 交付演练

这个公开仓只包含合成测试文件。历史 PR #1 验证了受保护分支、自动合并和 OCI 打包，历史工作流的产物名为 sample-image 和 sample-receipt。

C1 合成工单 #2 演练从实际工单到关联 PR，再到受保护的 `main` 合并及同版 CI。默认分支通过必需检查后，手动运行 `fleet-package.yml`，输入真实 PR、完整合并 SHA 和 linux/amd64。托管 Runner 生成 `fleet-image-<run>-<attempt>` 与 `fleet-build-<run>-<attempt>` 两份产物，记录 OCI 与归档摘要，供交付查询和幂等工单回写使用。

本仓只包含假数据，不部署，不调用模型。本地复跑测试：`python3 -m unittest discover -s tests -v`。

C1/C2 同成品合成 HTTP 夹具监听容器内 8000，提供 `/version`、`/healthz`、`/sample`。版本取构建的完整合并 SHA，样例取本仓 `fixture.txt`；`synthetic fault` 只在隔离代理携带明确测试头时制造样例失败。容器无外部服务或生产配置。Go 单测可用 `go test -v service.go service_test.go`。
