# go-envck

检查环境变量是否齐全，零依赖，部署前跑一下挺实用。

## 用法

```bash
go run . DATABASE_URL API_KEY=dev     # 直接列
go run . -f env.def                   # 从文件读，每行 KEY 或 KEY=默认值
```

缺失的（没设也没默认）会打印 `缺失:` 并以退出码 1 结束；有默认值但没设的打印 `使用默认:` 不算错。全齐就打印 OK 退出 0，接 CI 很合适。
