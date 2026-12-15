#!/usr/bin/env python3
"""Preview or explicitly deliver the aggregate DingoFS daily notice."""

import argparse
import http.client
import json
import os
import smtplib
import ssl
import sys
from email.message import EmailMessage
from pathlib import Path
from urllib.parse import urlencode


def notice(directory):
    # Both channels use the same aggregate. Never forward arbitrary draft
    # headers, original artifact paths, logs or attachments.
    daily = directory / "daily"
    if daily.is_symlink():
        raise ValueError("invalid daily directory")
    # Historical exports wrote the notification at the root.
    path = (daily if daily.exists() else directory) / "wecom.json"
    if path.is_symlink() or not path.is_file() or path.stat().st_size > 4096:
        raise ValueError("invalid daily notice")
    data = json.loads(path.read_text(encoding="utf-8"))
    text = data["text"]["content"]
    if (data["msgtype"] != "text" or not isinstance(text, str)
            or not text.startswith("DingoFS 回归日报 · ") or len(text.encode()) > 2048):
        raise ValueError("invalid daily notice")
    return text


def deliver_wecom(text):
    key = os.environ["DINGOFS_WECOM_KEY"]
    if not key:
        raise ValueError("missing webhook key")
    body = json.dumps({"msgtype": "text", "text": {"content": text}},
                      ensure_ascii=False).encode()
    client = http.client.HTTPSConnection("qyapi.weixin.qq.com", timeout=10)
    try:
        client.request("POST", "/cgi-bin/webhook/send?" + urlencode({"key": key}),
                       body, {"Content-Type": "application/json"})
        result = client.getresponse()
        if result.status != 200 or json.loads(result.read(4096)).get("errcode") != 0:
            raise RuntimeError("WeCom rejected the notice")
    finally:
        client.close()


def deliver_email(text):
    msg = EmailMessage()
    msg["Subject"] = text.splitlines()[0]
    msg["From"] = os.environ["DINGOFS_MAIL_FROM"]
    msg["To"] = os.environ["DINGOFS_MAIL_TO"]
    msg.set_content(text)
    with smtplib.SMTP_SSL(os.environ["DINGOFS_SMTP_HOST"],
                          int(os.environ.get("DINGOFS_SMTP_PORT", "465")),
                          timeout=10, context=ssl.create_default_context()) as smtp:
        smtp.login(os.environ["DINGOFS_SMTP_USER"], os.environ["DINGOFS_SMTP_PASSWORD"])
        if smtp.send_message(msg):
            raise RuntimeError("some recipients were refused")


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--history", type=Path, required=True)
    parser.add_argument("--channel", choices=("wecom", "email"))
    parser.add_argument("--send", action="store_true", help="deliver the preview to one channel")
    args = parser.parse_args(argv)
    if args.send and not args.channel:
        parser.error("--send requires --channel")
    try:
        text = notice(args.history)
        if not args.send:
            print(text, end="")
        elif args.channel == "wecom":
            deliver_wecom(text)
        else:
            deliver_email(text)
    except Exception as exc:
        # Exceptions from network libraries may contain addresses or secrets.
        print(f"Daily notice failed ({type(exc).__name__}). Check artifacts and channel settings.",
              file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
