package external

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestEvictedBlockRecovery(t *testing.T) {
	root := os.Getenv("DINGOFS_CHAOS_TOOL_PATH")
	if root == "" {
		t.Skip("requires pinned chaos tool")
	}
	c := testClient(t)
	c.root = root
	c.env.Chaos.Catalog = "config/catalog"
	dir := t.TempDir()
	if err := c.blockCatalog(dir); err != nil {
		t.Fatal(err)
	}
	const test = `
import sys, pathlib, hashlib, tempfile, os
from unittest.mock import patch
sys.path.insert(0,sys.argv[1])
import isolated_block as mod
P=pathlib.Path
token="A"*26
with tempfile.TemporaryDirectory() as temp:
    tmp=P(temp)
    disk=tmp/"dingofs-client-disk-tests"/token
    mount=disk/"mount"
    owner=tmp/("dingofs-"+token)
    owner.mkdir()
    (owner/"owner").write_text(token)
    cache=mount/"data0"/"member"/"cache"
    block=cache/"blocks"/"1"/"test"
    block.parent.mkdir(parents=True)
    block.write_bytes(b"payload")
    mod.valid_root=lambda p:p==disk
    mod.Path=lambda s:tmp/P(s).name if str(s).startswith("/tmp/dingofs-") else P(s)
    original=mod.re.fullmatch
    def match(pattern,s):
        return original(pattern,s.replace(str(tmp),"/tmp"))
    def rejects():
        try:mod.execute(p)
        except (ValueError,RuntimeError,OSError):return
        raise AssertionError("accepted invalid eviction")
    with patch.object(mod.re,"fullmatch",match),patch.object(P,"is_mount",lambda self:self==mount):
        p=dict(action="precheck",execution_id="123",run_root=disk,cache_dir=cache)
        p.update(action="inject",saved=mod.execute(p)["state"])
        p.update(action="recover",saved=mod.execute(p)["state"])
        block.rename(block.with_name("old"))
        block.write_bytes(b"payload")
        inode=block.stat().st_ino
        assert inode!=p["saved"]["inode"]
        result=mod.execute(p)
        assert result["status"]=="recovered" and result["state"]["refilled_inode"]==inode
        assert block.read_bytes()==b"payload" and block.stat().st_ino==inode
        os.link(block,block.with_name("alias"))
        rejects()
        block.with_name("alias").unlink()
        block.write_bytes(b"corrupt")
        rejects()
        block.unlink()
        result=mod.execute(p)
        assert result["status"]=="recovered" and result["state"]["evicted"] and not block.exists()
        block.write_bytes(b"replacement")
        rejects()
        assert block.read_bytes()==b"replacement"
        block.unlink()
        p["saved"]["dev"]+=1
        rejects()
        p["saved"]["dev"]-=1
        (owner/"owner").write_text("foreign")
        rejects()
        (owner/"owner").write_text(token)
        P(p["saved"]["backup"]).write_bytes(b"wrong!!")
        rejects()
`
	cmd := exec.CommandContext(t.Context(), "python3", "-I", "-B", "-c", test, filepath.Clean(dir))
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
}
