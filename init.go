package etcdconfig

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"go.etcd.io/etcd/api/v3/mvccpb"
	clientv3 "go.etcd.io/etcd/client/v3"
)

// NewEtcdConfig 创建etcd配置中心
func NewEtcdConfig(client *clientv3.Client, namespace string) (*EtcdConfig, error) {
	ec := &EtcdConfig{
		prefix: fmt.Sprintf("etcdconfig/%s/", namespace),
		client: client,
		cache:  sync.Map{},
	}
	// 获取所有配置
	err := fetchAllConfig(ec)
	if err != nil {
		return nil, err
	}
	// 监听配置变更
	go listenConfig(ec)
	// 监听配置变更
	return ec, nil
}

// 获取所有配置
func fetchAllConfig(ec *EtcdConfig) error {
	resp, err := ec.client.Get(context.Background(), ec.prefix, clientv3.WithPrefix())
	if err != nil {
		return err
	}
	// 将所有配置写入缓存
	for _, kv := range resp.Kvs {
		if kv == nil {
			continue
		}
		key, value := string(kv.Key), string(kv.Value)
		cutKey, ok := strings.CutPrefix(key, ec.prefix)
		if !ok {
			continue
		}
		ec.cache.Store(cutKey, value)
	}
	return nil
}

// 监听配置变更
func listenConfig(ec *EtcdConfig) {
	watchChan := ec.client.Watch(context.Background(), ec.prefix, clientv3.WithPrefix())
	for resp := range watchChan {
		// 更新配置
		for _, event := range resp.Events {
			kv := event.Kv
			if kv == nil {
				continue
			}
			cutKey, ok := strings.CutPrefix(string(kv.Key), ec.prefix)
			if !ok {
				continue
			}
			switch event.Type {
			case mvccpb.PUT:
				ec.cache.Store(cutKey, string(kv.Value))
			case mvccpb.DELETE:
				ec.cache.Delete(cutKey)
			default:
			}
		}
	}
}
