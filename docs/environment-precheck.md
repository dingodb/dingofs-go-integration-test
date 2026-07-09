# Environment Precheck

The scale framework does not deploy or restart DingoFS clients or distributed cache processes during a normal test run.

Use the explicit precheck command before running scale suites:

```bash
python3 tools/precheck_env.py --env env_40_dingofs_non_rdma_tmp --executor ssh
```

If the precheck fails, prepare the cluster outside the framework:

```text
deploy-distributed-cache cluster=40-dingofs dingo_cluster=v5.1
deploy-distributed-client cluster=40-dingofs dingo_cluster=v5.1
```

After deployment succeeds, run the scale suite or selected cases.
