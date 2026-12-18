package config

import (
	"fmt"
	"maps"
	"slices"

	"go.yaml.in/yaml/v3"
)

// InventorySummary lists declared capabilities only. It deliberately excludes
// SSH connection details, program paths, overrides and authentication material.
type InventorySummary struct {
	Cache      []CacheCapability            `json:"cache_capabilities,omitempty"`
	Check      *InventoryCheck              `json:"resource_check,omitempty"`
	Version    int                          `json:"version"`
	ID         string                       `json:"id"`
	LockSource string                       `json:"lock_source"`
	MinIO      *MinIOSummary                `json:"minio,omitempty"`
	Hosts      []string                     `json:"hosts,omitempty"`
	Attached   map[string]string            `json:"attached,omitempty"`
	Managed    []string                     `json:"managed_hosts,omitempty"`
	PortRange  []int                        `json:"port_range,omitempty"`
	Borrowed   []string                     `json:"borrowed_groups,omitempty"`
	Pools      map[string]int               `json:"isolated_pool_sizes,omitempty"`
	Nodes      map[string][]PoolNodeSummary `json:"isolated_pool_nodes,omitempty"`
	Workers    []string                     `json:"workers,omitempty"`
}

type MinIOSummary struct {
	Endpoint string `json:"s3_endpoint"`
	Bucket   string `json:"s3_bucketname"`
}

type PoolNodeSummary struct {
	ID         string `json:"id"`
	Host       string `json:"host"`
	ListenIP   string `json:"listen_ip,omitempty"`
	ListenPort int    `json:"listen_port,omitempty"`
	WorkRoot   string `json:"work_root"`
}

func InspectInventory(path string) (InventorySummary, error) {
	return InspectInventorySelection(path, InventoryInit{})
}

func InspectInventorySelection(path string, selection InventoryInit) (InventorySummary, error) {
	var info InventorySummary
	file, err := checkedInventory(path)
	if err != nil {
		return info, err
	}
	e := file.Environment
	info.ID, info.Version = e.ID, *file.Version
	if file.minio != nil {
		info.MinIO = &MinIOSummary{Endpoint: file.minio.S3.Endpoint, Bucket: file.minio.S3.Bucket}
	}
	info.LockSource = "DINGOFS_ENV_LOCK_DIR"
	if e.Lock != nil && e.Lock.Remote != nil {
		info.LockSource = "ssh:" + e.Lock.Remote.Name
	} else if e.Lock != nil && e.Lock.Directory != "" {
		info.LockSource = "environment.lock.directory"
	}
	info.Hosts = slices.Sorted(maps.Keys(e.Hosts))
	info.Workers = slices.Sorted(maps.Keys(e.Workers))
	if c := e.Clients; c != nil {
		info.Managed = c.ManagedHosts
		info.Attached = map[string]string{}
		for role, m := range c.Attached {
			info.Attached[role] = m.Host
		}
		if c.Settings.Runtime != nil {
			info.PortRange = c.Settings.Runtime.Ports.Range
		}
	}
	info.Borrowed = slices.Sorted(maps.Keys(file.CacheGroups))
	info.Pools = map[string]int{}
	info.Nodes = map[string][]PoolNodeSummary{}
	for name, p := range file.CachePools {
		info.Pools[name] = len(p.Nodes)
		for _, id := range p.Nodes {
			n := file.CacheNodes[id]
			u := PoolNodeSummary{ID: id, Host: n.HostName, ListenIP: inventoryCacheIP(n), ListenPort: inventoryCachePort(n), WorkRoot: n.WorkRoot}
			info.Nodes[name] = append(info.Nodes[name], u)
		}
	}
	err = info.capabilities(file, selection)
	return info, err
}

// Compare source fields so an omitted default remains distinguishable from an
// explicit setting. Mapping order and comments are immaterial. Sequence order
// is significant (in particular for managed.hosts). Never emit either value.
func DiffInventories(left, right string) ([]string, error) {
	a, err := checkedInventory(left)
	if err != nil {
		return nil, err
	}
	b, err := checkedInventory(right)
	if err != nil {
		return nil, err
	}
	changes := []string{}
	if *a.Version != *b.Version {
		changes = append(changes, "~ version")
	}
	var compare func(string, *yaml.Node, *yaml.Node)
	compare = func(path string, x, y *yaml.Node) {
		switch {
		case x == nil:
			changes = append(changes, "+ "+path)
		case y == nil:
			changes = append(changes, "- "+path)
		case x.Kind != y.Kind || x.ShortTag() != y.ShortTag():
			changes = append(changes, "~ "+path)
		case x.Kind == yaml.MappingNode:
			for i := 0; i < len(x.Content); i += 2 {
				k := x.Content[i].Value
				compare(path+"."+k, x.Content[i+1], mappingValue(y, k))
			}
			for i := 0; i < len(y.Content); i += 2 {
				k := y.Content[i].Value
				if mappingValue(x, k) == nil {
					compare(path+"."+k, nil, y.Content[i+1])
				}
			}
		case x.Kind == yaml.SequenceNode:
			for i := 0; i < max(len(x.Content), len(y.Content)); i++ {
				var l, r *yaml.Node
				if i < len(x.Content) {
					l = x.Content[i]
				}
				if i < len(y.Content) {
					r = y.Content[i]
				}
				compare(fmt.Sprintf("%s[%d]", path, i), l, r)
			}
		case x.Value != y.Value:
			changes = append(changes, "~ "+path)
		}
	}
	compare("environment", a.origin, b.origin)
	// Match reservations by full endpoint. Two hosts may reuse a port.
	type endpoint struct {
		ip   string
		port int
	}
	listener := func(n cacheNodeDocument) endpoint {
		return endpoint{inventoryHost(inventoryCacheIP(n)), inventoryCachePort(n)}
	}
	for name, old := range a.CachePools {
		next, ok := b.CachePools[name]
		moved := !ok || len(old.Nodes) > len(next.Nodes)
		positions := map[endpoint]int{}
		for i, id := range old.Nodes {
			if ep := listener(a.CacheNodes[id]); ep.ip != "" && ep.port != 0 {
				positions[ep] = i
			}
		}
		for i, id := range next.Nodes {
			before, exists := positions[listener(b.CacheNodes[id])]
			if i < len(old.Nodes) && id != old.Nodes[i] || exists && before != i {
				moved = true
			}
		}
		if moved {
			field := "remote_cache.isolated_pools." + name
			if len(old.Nodes) > 0 && a.CacheNodes[old.Nodes[0]].portField != "" {
				field = a.CacheNodes[old.Nodes[0]].portField
			}
			changes = append(changes, "! environment."+a.field(field)+"  请核对成员顺序、实例身份和目录绑定")
		}
	}
	slices.Sort(changes)
	return changes, nil
}
