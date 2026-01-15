package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

/*
Kubernetes Go Client
Java 对比：类似 Fabric8 Kubernetes Client
Go 优势：官方客户端，性能好，功能完整

本示例演示：
1. 连接 Kubernetes 集群
2. 创建/删除 Pod
3. 列出 Pod
4. 监听 Pod 状态变化
5. 动态扩缩容
*/

func main() {
	// 1. 创建 Kubernetes 客户端
	clientset, err := createK8sClient()
	if err != nil {
		log.Fatalf("Failed to create K8s client: %v", err)
	}

	fmt.Println("=== Kubernetes Go Client Demo ===\n")

	// 2. 列出所有 Pod
	fmt.Println("1. Listing Pods...")
	listPods(clientset, "default")

	// 3. 创建 Pod
	fmt.Println("\n2. Creating Pod...")
	createPod(clientset, "default", "test-pod")

	// 4. 获取 Pod 详情
	fmt.Println("\n3. Getting Pod details...")
	getPod(clientset, "default", "test-pod")

	// 5. 删除 Pod
	fmt.Println("\n4. Deleting Pod...")
	deletePod(clientset, "default", "test-pod")

	// 6. 扩缩容 Deployment
	fmt.Println("\n5. Scaling Deployment...")
	scaleDeployment(clientset, "default", "go-app", 5)

	// 7. 监听 Pod 状态变化
	fmt.Println("\n6. Watching Pod events...")
	watchPods(clientset, "default")
}

// createK8sClient 创建 Kubernetes 客户端
func createK8sClient() (*kubernetes.Clientset, error) {
	var config *rest.Config
	var err error

	// 尝试使用集群内配置（Pod 内运行）
	config, err = rest.InClusterConfig()
	if err != nil {
		// 使用 kubeconfig 文件（本地运行）
		kubeconfig := filepath.Join(homedir.HomeDir(), ".kube", "config")
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			return nil, fmt.Errorf("failed to build config: %v", err)
		}
	}

	// 创建 clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create clientset: %v", err)
	}

	return clientset, nil
}

// listPods 列出所有 Pod
func listPods(clientset *kubernetes.Clientset, namespace string) {
	pods, err := clientset.CoreV1().Pods(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		log.Printf("Failed to list pods: %v", err)
		return
	}

	fmt.Printf("Found %d pods in namespace %s:\n", len(pods.Items), namespace)
	for _, pod := range pods.Items {
		fmt.Printf("  - %s (Status: %s)\n", pod.Name, pod.Status.Phase)
	}
}

// createPod 创建 Pod
func createPod(clientset *kubernetes.Clientset, namespace, name string) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			Labels: map[string]string{
				"app": "test",
			},
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:  "nginx",
					Image: "nginx:latest",
					Ports: []corev1.ContainerPort{
						{
							ContainerPort: 80,
						},
					},
				},
			},
		},
	}

	result, err := clientset.CoreV1().Pods(namespace).Create(context.TODO(), pod, metav1.CreateOptions{})
	if err != nil {
		log.Printf("Failed to create pod: %v", err)
		return
	}

	fmt.Printf("Created pod: %s\n", result.Name)
}

// getPod 获取 Pod 详情
func getPod(clientset *kubernetes.Clientset, namespace, name string) {
	pod, err := clientset.CoreV1().Pods(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		log.Printf("Failed to get pod: %v", err)
		return
	}

	fmt.Printf("Pod: %s\n", pod.Name)
	fmt.Printf("  Status: %s\n", pod.Status.Phase)
	fmt.Printf("  Node: %s\n", pod.Spec.NodeName)
	fmt.Printf("  IP: %s\n", pod.Status.PodIP)
	fmt.Printf("  Created: %s\n", pod.CreationTimestamp)
}

// deletePod 删除 Pod
func deletePod(clientset *kubernetes.Clientset, namespace, name string) {
	err := clientset.CoreV1().Pods(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
	if err != nil {
		log.Printf("Failed to delete pod: %v", err)
		return
	}

	fmt.Printf("Deleted pod: %s\n", name)
}

// scaleDeployment 扩缩容 Deployment
func scaleDeployment(clientset *kubernetes.Clientset, namespace, name string, replicas int32) {
	// 获取 Deployment
	deployment, err := clientset.AppsV1().Deployments(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		log.Printf("Failed to get deployment: %v", err)
		return
	}

	// 更新副本数
	deployment.Spec.Replicas = &replicas

	// 更新 Deployment
	_, err = clientset.AppsV1().Deployments(namespace).Update(context.TODO(), deployment, metav1.UpdateOptions{})
	if err != nil {
		log.Printf("Failed to scale deployment: %v", err)
		return
	}

	fmt.Printf("Scaled deployment %s to %d replicas\n", name, replicas)
}

// watchPods 监听 Pod 状态变化
func watchPods(clientset *kubernetes.Clientset, namespace string) {
	watcher, err := clientset.CoreV1().Pods(namespace).Watch(context.TODO(), metav1.ListOptions{})
	if err != nil {
		log.Printf("Failed to watch pods: %v", err)
		return
	}
	defer watcher.Stop()

	fmt.Println("Watching pod events (Ctrl+C to stop)...")

	// 监听事件（示例：只监听 10 个事件）
	count := 0
	for event := range watcher.ResultChan() {
		pod := event.Object.(*corev1.Pod)
		fmt.Printf("Event: %s - Pod: %s (Status: %s)\n", event.Type, pod.Name, pod.Status.Phase)

		count++
		if count >= 10 {
			break
		}
	}
}

/*
使用说明：

1. 安装依赖：
   go get k8s.io/client-go@latest
   go get k8s.io/api@latest
   go get k8s.io/apimachinery@latest

2. 本地运行（使用 ~/.kube/config）：
   go run operator/k8s_client.go

3. 集群内运行（使用 ServiceAccount）：
   # 构建镜像
   docker build -t k8s-operator:latest .

   # 部署到 K8s
   kubectl apply -f operator-deployment.yaml

4. 常用操作：

   // 列出所有命名空间
   namespaces, _ := clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})

   // 创建 Service
   service := &corev1.Service{...}
   clientset.CoreV1().Services(namespace).Create(ctx, service, metav1.CreateOptions{})

   // 创建 ConfigMap
   configMap := &corev1.ConfigMap{...}
   clientset.CoreV1().ConfigMaps(namespace).Create(ctx, configMap, metav1.CreateOptions{})

   // 创建 Deployment
   deployment := &appsv1.Deployment{...}
   clientset.AppsV1().Deployments(namespace).Create(ctx, deployment, metav1.CreateOptions{})

   // 获取 Node 信息
   nodes, _ := clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})

   // 获取 Events
   events, _ := clientset.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{})

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     功能        │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ 客户端库        │ Fabric8          │ client-go       │
│ 配置方式        │ Config           │ rest.Config     │
│ 资源操作        │ client.pods()    │ Pods()          │
│ 监听事件        │ Watcher          │ Watch()         │
│ 性能            │ 中               │ 高              │
└─────────────────┴──────────────────┴─────────────────┘

实际应用场景：

1. 自定义控制器（Operator）：
   - 监听自定义资源变化
   - 自动化运维操作
   - 实现复杂的部署逻辑

2. CI/CD 集成：
   - 自动部署应用
   - 滚动更新
   - 金丝雀发布

3. 监控和告警：
   - 收集 Pod 状态
   - 检测异常
   - 自动修复

4. 资源管理：
   - 自动扩缩容
   - 资源配额管理
   - 成本优化

5. 多集群管理：
   - 跨集群部署
   - 灾难恢复
   - 流量调度

最佳实践：

1. 使用 Informer 而不是直接 Watch：
   - 本地缓存，减少 API 调用
   - 自动重连
   - 事件去重

2. 使用 WorkQueue 处理事件：
   - 异步处理
   - 失败重试
   - 限流

3. 实现 Reconcile 循环：
   - 声明式 API
   - 幂等操作
   - 错误处理

4. 使用 RBAC 控制权限：
   - 最小权限原则
   - ServiceAccount
   - Role/RoleBinding

5. 监控和日志：
   - 暴露指标
   - 结构化日志
   - 分布式追踪

Operator 框架：
- Kubebuilder：官方推荐
- Operator SDK：RedHat 维护
- KUDO：声明式 Operator

生产环境示例：
https://github.com/kubernetes/sample-controller
*/
