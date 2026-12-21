package cases

import "fmt"

func registerReadRefresh(id, profile string, mutations ...string) {
	p := invalidationPlan{profile: profile, mutations: mutations}
	var steps []workflowStep
	for i := 0; i <= len(mutations); i++ {
		v := fmt.Sprintf("v%d", i+1)
		steps = append(steps, workflowStep{Operation: "发布" + v, Checks: []string{v + "/written"}})
		for _, read := range []string{"first", "repeat"} {
			key := v + "/" + read
			steps = append(steps, workflowStep{Operation: "直接读取" + key, Checks: []string{key + "/content", key + "/path"}})
		}
	}
	tag := "local-cache"
	if profile != "local-read-cto" {
		tag = "remote-cache"
	}
	registerConsistencyCase(id, p.run, p.registration, []string{"multi-client", "cache-refresh", "path-evidence", "invalidation", tag}, steps)
}

func init() {
	registerReadRefresh("cache.refresh_local_overwrite", "local-read-cto", "overwrite")
	registerReadRefresh("cache.refresh_local_recreate", "local-read-cto", "recreate")
	registerReadRefresh("cache.refresh_local_cycles", "local-read-cto", "overwrite", "overwrite", "recreate", "overwrite")
	{
		p := invalidationPlan{profile: "local-read-writeback", mutations: []string{"shorten"}}
		registerConsistencyCase("cache.refresh_writeback_shorten", p.run, p.registration, []string{"multi-client", "cache-refresh", "path-evidence", "invalidation", "local-cache"}, []workflowStep{
			{Operation: "发布v1", Checks: []string{"v1/written", "v1/stage"}},
			{Operation: "直接读取v1/first", Checks: []string{"v1/first/content", "v1/first/path"}},
			{Operation: "直接读取v1/repeat", Checks: []string{"v1/repeat/content", "v1/repeat/path"}},
			{Operation: "发布v2", Checks: []string{"v2/written", "v2/stage"}},
			{Operation: "直接读取v2/first", Checks: []string{"v2/first/content", "v2/first/path"}},
			{Operation: "直接读取v2/repeat", Checks: []string{"v2/repeat/content", "v2/repeat/path"}},
		})
	}
	{
		p := invalidationPlan{profile: "local-read-writeback", mutations: []string{"replace"}}
		registerConsistencyCase("cache.refresh_writeback_replace", p.run, p.registration, []string{"multi-client", "cache-refresh", "path-evidence", "invalidation", "local-cache"}, []workflowStep{
			{Operation: "发布v1", Checks: []string{"v1/written", "v1/stage"}},
			{Operation: "直接读取v1/first", Checks: []string{"v1/first/content", "v1/first/path"}},
			{Operation: "直接读取v1/repeat", Checks: []string{"v1/repeat/content", "v1/repeat/path"}},
			{Operation: "发布v2", Checks: []string{"v2/written", "v2/stage"}},
			{Operation: "直接读取v2/first", Checks: []string{"v2/first/content", "v2/first/path"}},
			{Operation: "直接读取v2/repeat", Checks: []string{"v2/repeat/content", "v2/repeat/path"}},
		})
	}
	registerReadRefresh("cache.refresh_remote_shorten", "remote-fill-cto", "shorten")
	registerReadRefresh("cache.refresh_remote_replace", "remote-fill-cto", "replace")
	registerReadRefresh("cache.refresh_remote_cycles", "remote-fill-cto", "overwrite", "shorten", "recreate", "overwrite")
	registerReadRefresh("cache.refresh_layered_recreate", "layered-fill-cto", "recreate")
	registerReadRefresh("cache.refresh_layered_replace", "layered-fill-cto", "replace")
	registerReadRefresh("cache.refresh_layered_cycles", "layered-fill-cto", "overwrite", "shorten", "recreate", "overwrite")
}
