import contextlib
import io
import json
import os
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from tools import send_report_daily as daily


class TestDaily(unittest.TestCase):
    text = "DingoFS 回归日报 · 2026-01-01 UTC\n整套执行 2 次。\n"

    def test_nested_daily_precedes_legacy_notice(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "wecom.json").write_text("stale")
            (root / "daily").mkdir()
            (root / "daily/wecom.json").write_text(json.dumps({
                "msgtype": "text", "text": {"content": self.text}}))
            self.assertEqual(daily.notice(root), self.text)

    def test_preview_only(self):
        with tempfile.TemporaryDirectory() as tmp:
            Path(tmp, "wecom.json").write_text(json.dumps({
                "msgtype": "text", "text": {"content": self.text}}), encoding="utf-8")
            with patch.object(daily, "deliver_wecom") as wecom, \
                    patch.object(daily, "deliver_email") as email, \
                    contextlib.redirect_stdout(io.StringIO()) as buf:
                self.assertEqual(daily.main(["--history", tmp, "--channel", "wecom"]), 0)
                self.assertEqual(buf.getvalue(), self.text)
                wecom.assert_not_called()
                email.assert_not_called()

    @patch.dict(os.environ, {"DINGOFS_WECOM_KEY": "dummy"})
    @patch.object(daily.http.client, "HTTPSConnection")
    def test_wecom_rejection(self, conn):
        result = conn.return_value.getresponse.return_value
        result.status = 200
        result.read.return_value = b'{"errcode":1}'
        with self.assertRaises(RuntimeError):
            daily.deliver_wecom(self.text)
        conn.return_value.close.assert_called_once()
        self.assertEqual(json.loads(conn.return_value.request.call_args.args[2])["text"]["content"], self.text)

    @patch.dict(os.environ, {"DINGOFS_MAIL_FROM": "ci@example.invalid",
                             "DINGOFS_MAIL_TO": "qa@example.invalid",
                             "DINGOFS_SMTP_HOST": "example.invalid",
                             "DINGOFS_SMTP_USER": "dev", "DINGOFS_SMTP_PASSWORD": "dummy"})
    @patch.object(daily.smtplib, "SMTP_SSL")
    def test_email(self, conn):
        smtp = conn.return_value.__enter__.return_value
        smtp.send_message.return_value = {}
        daily.deliver_email(self.text)
        msg = smtp.send_message.call_args.args[0]
        self.assertEqual(msg.get_content(), self.text)
        self.assertEqual(msg["To"], "qa@example.invalid")
        self.assertNotIn("dummy", str(msg))
