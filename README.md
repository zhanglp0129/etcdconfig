# etcdconfig

## 使用

### 导入依赖
```bash
go get -u github.com/zhanglp0129/etcdconfig
```

### 添加配置
在etcd后台添加键值，其中键的命名规范为`etcdconfig/<namespace>/<name>`

### 使用配置
```go
func main() {
    // 连接etcd
    cli, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"localhost:2379", "localhost:22379", "localhost:32379"},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer cli.Close()
    // 创建etcd配置
    ec, err := etcdconfig.NewEtcdConfig(cli, "namespace")
    if err != nil {
        log.Fatal(err)
    }
    // 读取配置
    fmt.Println(ec.Get("name1", ""))   // 字符串类型
    fmt.Println(ec.GetInt("name2", 0)) // int64类型
    v := map[string]any
    _ = er.GetJSON("name3", &v) // json格式
    
}
```