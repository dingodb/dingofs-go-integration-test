from pathlib import Path

import pytest

from dingofs_scale_test.config.loader import load_env, load_profile
from dingofs_scale_test.config.validator import ConfigValidationError


def test_load_env_example():
    env = load_env(Path("envs/example.yaml"))
    assert env.name == "example"
    assert env.ssh.user == "dingofs"
    assert env.clusters[0].nodes[0].host == "127.0.0.1"
    assert "client" in env.clusters[0].nodes[0].roles


def test_load_env_40_reference_config():
    env = load_env(Path("envs/env_40_dingofs_non_rdma_tmp.yaml"))
    assert env.name == "env_40_dingofs_non_rdma_tmp"
    assert env.ssh.user == "dingofs"
    assert env.clusters[0].mds_addr == "10.220.32.40:26900,10.220.32.41:26900,10.220.32.42:26900"
    assert [node.host for node in env.clusters[0].nodes] == ["10.220.32.40", "10.220.32.41", "10.220.32.42"]
    assert env.clusters[0].nodes[0].paths.mount == "/home/dingofs/mount_dingofs"


def test_load_profile_smoke():
    profile = load_profile(Path("profiles/smoke.yaml"))
    assert profile.concurrency.global_limit == 2
    assert profile.collection.logs is True


def test_missing_config_file_has_clear_error(tmp_path):
    with pytest.raises(ConfigValidationError, match="does not exist"):
        load_env(tmp_path / "missing.yaml")


def test_invalid_roles_type_has_clear_error(tmp_path):
    path = tmp_path / "bad.yaml"
    path.write_text(
        """
name: bad
ssh: {user: dingofs}
clusters:
  - name: c
    nodes:
      - host: 127.0.0.1
        roles: client
        paths: {mount: /mnt, workdir: /tmp, logs: /tmp/logs}
""",
        encoding="utf-8",
    )
    with pytest.raises(ConfigValidationError, match="roles must be a list"):
        load_env(path)


def test_invalid_concurrency_has_clear_error(tmp_path):
    path = tmp_path / "bad-profile.yaml"
    path.write_text("concurrency: {global: 0, per_host: 1}\n", encoding="utf-8")
    with pytest.raises(ConfigValidationError, match="concurrency values must be positive"):
        load_profile(path)


def test_empty_cluster_node_fields_have_clear_error(tmp_path):
    path = tmp_path / "bad-env.yaml"
    path.write_text(
        """
name: bad
ssh: {user: dingofs}
clusters:
  - name: ""
    nodes:
      - host: 127.0.0.1
        roles: [client]
        paths: {mount: /mnt, workdir: /tmp, logs: /tmp/logs}
""",
        encoding="utf-8",
    )
    with pytest.raises(ConfigValidationError, match="cluster.name"):
        load_env(path)


def test_cluster_without_nodes_has_clear_error(tmp_path):
    path = tmp_path / "bad-env.yaml"
    path.write_text(
        """
name: bad
ssh: {user: dingofs}
clusters:
  - name: c1
    nodes: []
""",
        encoding="utf-8",
    )
    with pytest.raises(ConfigValidationError, match="must define at least one node"):
        load_env(path)


def test_empty_node_path_has_clear_error(tmp_path):
    path = tmp_path / "bad-env.yaml"
    path.write_text(
        """
name: bad
ssh: {user: dingofs}
clusters:
  - name: c1
    nodes:
      - host: 127.0.0.1
        roles: [client]
        paths: {mount: "", workdir: /tmp, logs: /tmp/logs}
""",
        encoding="utf-8",
    )
    with pytest.raises(ConfigValidationError, match="node.paths.mount"):
        load_env(path)


def test_empty_node_host_and_whitespace_role_have_clear_error(tmp_path):
    path = tmp_path / "bad-env.yaml"
    path.write_text(
        """
name: bad
ssh: {user: dingofs}
clusters:
  - name: c1
    nodes:
      - host: ""
        roles: ["   "]
        paths: {mount: /mnt, workdir: /tmp, logs: /tmp/logs}
""",
        encoding="utf-8",
    )
    with pytest.raises(ConfigValidationError, match="node.host"):
        load_env(path)


def test_whitespace_role_has_clear_error(tmp_path):
    path = tmp_path / "bad-env.yaml"
    path.write_text(
        """
name: bad
ssh: {user: dingofs}
clusters:
  - name: c1
    nodes:
      - host: 127.0.0.1
        roles: ["   "]
        paths: {mount: /mnt, workdir: /tmp, logs: /tmp/logs}
""",
        encoding="utf-8",
    )
    with pytest.raises(ConfigValidationError, match="roles must be a list"):
        load_env(path)


def test_invalid_per_host_and_timeout_have_clear_error(tmp_path):
    per_host = tmp_path / "bad-per-host.yaml"
    per_host.write_text("concurrency: {global: 1, per_host: 0}\n", encoding="utf-8")
    with pytest.raises(ConfigValidationError, match="concurrency values must be positive"):
        load_profile(per_host)

    timeout = tmp_path / "bad-timeout.yaml"
    timeout.write_text("concurrency: {global: 1, per_host: 1}\ntimeouts: {case_sec: 0}\n", encoding="utf-8")
    with pytest.raises(ConfigValidationError, match="timeout values must be positive"):
        load_profile(timeout)
