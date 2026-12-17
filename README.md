# Solo Fleet 交付演练

这个公开仓只包含合成测试文件。演练顺序是提交 PR、在 GitHub 托管 Ubuntu 上跑必需检查、由 GitHub 自动合并、从受保护的 `main` 构建并保存 OCI 成品。

Actions 中的 `build + test + lint` 是分支必需检查。打包作业绑定 `main` 上通过检查的合并提交。每次成功运行附有 `sample-image` 和 `sample-receipt` 两份产物，记录 PR、提交、镜像摘要、归档摘要及产物编号和摘要。

本地复跑测试：`python3 -m unittest discover -s tests -v`。
