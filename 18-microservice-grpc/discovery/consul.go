package discovery

import (
	"fmt"
	"log"

	"github.com/hashicorp/consul/api"
)

// ConsulRegistry Consul 服务注册与发现
// Java 对比：类似 Spring Cloud Consul
// Go 优势：直接使用 Consul API，无需框架封装
type ConsulRegistry struct {
	client *api.Client
}

// NewConsulRegistry 创建 Consul 注册中心
func NewConsulRegistry(address string) (*ConsulRegistry, error) {
	config := api.DefaultConfig()
	config.Address = address

	client, err := api.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("create consul client error: %v", err)
	}

	return &ConsulRegistry{client: client}, nil
}

// Register 注册服务
func (r *ConsulRegistry) Register(serviceName, serviceID, address string, port int, tags []string) error {
	registration := &api.AgentServiceRegistration{
		ID:      serviceID,
		Name:    serviceName,
		Address: address,
		Port:    port,
		Tags:    tags,
		Check: &api.AgentServiceCheck{
			// gRPC 健康检查
			GRPC:                           fmt.Sprintf("%s:%d", address, port),
			Interval:                       "10s",
			Timeout:                        "3s",
			DeregisterCriticalServiceAfter: "30s",
		},
	}

	err := r.client.Agent().ServiceRegister(registration)
	if err != nil {
		return fmt.Errorf("register service error: %v", err)
	}

	log.Printf("[CONSUL] Service registered: %s (ID: %s, Address: %s:%d)",
		serviceName, serviceID, address, port)
	return nil
}

// Deregister 注销服务
func (r *ConsulRegistry) Deregister(serviceID string) error {
	err := r.client.Agent().ServiceDeregister(serviceID)
	if err != nil {
		return fmt.Errorf("deregister service error: %v", err)
	}

	log.Printf("[CONSUL] Service deregistered: %s", serviceID)
	return nil
}

// Discover 发现服务
func (r *ConsulRegistry) Discover(serviceName string) ([]*api.ServiceEntry, error) {
	services, _, err := r.client.Health().Service(serviceName, "", true, nil)
	if err != nil {
		return nil, fmt.Errorf("discover service error: %v", err)
	}

	if len(services) == 0 {
		return nil, fmt.Errorf("no available service: %s", serviceName)
	}

	log.Printf("[CONSUL] Discovered %d instances of service: %s", len(services), serviceName)
	return services, nil
}

// GetServiceAddress 获取服务地址（简单轮询）
func (r *ConsulRegistry) GetServiceAddress(serviceName string) (string, error) {
	services, err := r.Discover(serviceName)
	if err != nil {
		return "", err
	}

	// 简单返回第一个健康的实例
	// 生产环境应使用负载均衡算法（轮询、随机、一致性哈希等）
	service := services[0]
	address := fmt.Sprintf("%s:%d", service.Service.Address, service.Service.Port)

	return address, nil
}

// WatchService 监听服务变化（简化版）
func (r *ConsulRegistry) WatchService(serviceName string, callback func([]*api.ServiceEntry)) {
	// 使用 Consul 的 Watch 机制监听服务变化
	// 这里是简化实现，生产环境应使用 consul/watch 包
	go func() {
		var lastIndex uint64
		for {
			services, meta, err := r.client.Health().Service(serviceName, "", true, &api.QueryOptions{
				WaitIndex: lastIndex,
			})
			if err != nil {
				log.Printf("[CONSUL] Watch service error: %v", err)
				continue
			}

			if meta.LastIndex != lastIndex {
				lastIndex = meta.LastIndex
				callback(services)
			}
		}
	}()
}
