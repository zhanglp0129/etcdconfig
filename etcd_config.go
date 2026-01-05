package etcdconfig

import (
	"strconv"
	"sync"
	"unsafe"

	"github.com/bytedance/sonic"
	clientv3 "go.etcd.io/etcd/client/v3"
	"gopkg.in/yaml.v3"
)

// EtcdConfig etcd配置中心
type EtcdConfig struct {
	prefix string
	client *clientv3.Client
	cache  sync.Map // string: string
}

// Get 获取字符串类型配置
func (ec *EtcdConfig) Get(name string, defaultValue string) string {
	value, ok := ec.cache.Load(name)
	if !ok {
		return defaultValue
	}
	return value.(string)
}

// GetInt 获取int64类型配置
func (ec *EtcdConfig) GetInt(name string, defaultValue int64) int64 {
	value, ok := ec.cache.Load(name)
	if !ok {
		return defaultValue
	}
	res, err := strconv.ParseInt(value.(string), 10, 64)
	if err != nil {
		return defaultValue
	}
	return res
}

// GetUint 获取uint64类型配置
func (ec *EtcdConfig) GetUint(name string, defaultValue uint64) uint64 {
	value, ok := ec.cache.Load(name)
	if !ok {
		return defaultValue
	}
	res, err := strconv.ParseUint(value.(string), 10, 64)
	if err != nil {
		return defaultValue
	}
	return res
}

// GetBool 获取bool类型配置
func (ec *EtcdConfig) GetBool(name string, defaultValue bool) bool {
	value, ok := ec.cache.Load(name)
	if !ok {
		return defaultValue
	}
	res, err := strconv.ParseBool(value.(string))
	if err != nil {
		return defaultValue
	}
	return res
}

// GetFloat 获取float64类型配置
func (ec *EtcdConfig) GetFloat(name string, defaultValue float64) float64 {
	value, ok := ec.cache.Load(name)
	if !ok {
		return defaultValue
	}
	res, err := strconv.ParseFloat(value.(string), 64)
	if err != nil {
		return defaultValue
	}
	return res
}

// GetJSON 获取json格式配置
func (ec *EtcdConfig) GetJSON(name string, v any) error {
	value, ok := ec.cache.Load(name)
	if !ok {
		return nil
	}
	return sonic.UnmarshalString(value.(string), v)
}

// GetYaml 获取yaml格式配置
func (ec *EtcdConfig) GetYaml(name string, v any) error {
	value, ok := ec.cache.Load(name)
	if !ok {
		return nil
	}
	s := value.(string)
	valueBytes := unsafe.Slice(unsafe.StringData(s), len(s))
	return yaml.Unmarshal(valueBytes, v)
}
