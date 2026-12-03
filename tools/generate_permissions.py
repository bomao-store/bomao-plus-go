#!/usr/bin/env python3
"""Generate docs/permissions.md from testdata/java_routes.json."""
import json
import sys
from pathlib import Path

SRC = Path(sys.argv[1]) if len(sys.argv) > 1 else Path("testdata/java_routes.json")
OUT = Path(sys.argv[2]) if len(sys.argv) > 2 else Path("docs/permissions.md")


def main():
    routes = json.loads(SRC.read_text(encoding="utf-8"))
    public = [r for r in routes if r["public"]]
    optional = [r for r in routes if r["access"] == "optional"]
    no_authority = [r for r in routes if not r["public"] and r["authority"] == "none"]
    guarded = [r for r in routes if r["authority"] != "none"]
    lines = [
        "# 路由与权限清单",
        "",
        "由 `testdata/java_routes.json`（从 Java 控制器注解提取）生成。",
        "",
        f"- 路由总数：{len(routes)}",
        f"- 需权限路由：{len(guarded)}",
        f"- 公开路由：{len(public)}",
        f"- 仅需登录、无 authority 的路由：{len(no_authority)}",
        f"- URL 放行但仍执行 @PreAuthorize 的路由：{len(optional)}",
        "",
        "## 公开路由",
        "",
        "| 方法 | 路径 |",
        "|---|---|",
    ]
    for r in sorted(public, key=lambda x: (x["path"], x["method"])):
        lines.append(f"| {r['method']} | `{r['path']}` |")
    lines += ["", "## 仅需登录（无 authority）", "", "| 方法 | 路径 |", "|---|---|"]
    for r in sorted(no_authority, key=lambda x: (x["path"], x["method"])):
        lines.append(f"| {r['method']} | `{r['path']}` |")
    lines += ["", "## 权限路由", "", "| 方法 | 路径 | authority |", "|---|---|---|"]
    for r in sorted(guarded, key=lambda x: (x["path"], x["method"])):
        lines.append(f"| {r['method']} | `{r['path']}` | `{r['authority']}` |")
    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(f"wrote {OUT}")


if __name__ == "__main__":
    main()
