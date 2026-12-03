#!/usr/bin/env python3
"""Generate docs/entities.md from the Java @TableName entities."""
import re
import sys
from pathlib import Path

JAVA_ROOT = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(
    "/Users/panyoujie/develop/buykjzh/后台管理/bomaos-admin-api/src/main/java"
)
OUT = Path(sys.argv[2]) if len(sys.argv) > 2 else Path("docs/entities.md")
TABLE_RE = re.compile(r'@TableName\s*\(\s*(?:value\s*=\s*)?"([^"]+)"')
CLASS_RE = re.compile(r"public\s+class\s+(\w+)")
FIELD_RE = re.compile(r"private\s+([\w.$]+(?:\s*<[^;]+?>)?(?:\[\])?)\s+(\w+)\s*;")


def main():
    rows = []
    for file in sorted(JAVA_ROOT.rglob("*.java")):
        src = file.read_text(encoding="utf-8")
        table = TABLE_RE.search(src)
        cls = CLASS_RE.search(src)
        if not table or not cls:
            continue
        fields = [f"{t} {n}" for t, n in FIELD_RE.findall(src)]
        rows.append((cls.group(1), table.group(1), ", ".join(fields)))
    lines = ["# 实体与表", "", "从 Java 实体 `@TableName` 提取；Go 模型见 `internal/model/entities_generated.go`。", "",
             "| Java 类 | 表 | 字段 |", "|---|---|---|"]
    for cls, table, fields in rows:
        lines.append(f"| {cls} | `{table}` | {fields} |")
    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(f"wrote {OUT} ({len(rows)} entities)")


if __name__ == "__main__":
    main()
