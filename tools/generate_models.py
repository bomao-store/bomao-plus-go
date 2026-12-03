#!/usr/bin/env python3
"""Generate Go GORM models from the Java @TableName entities.

The generated file is a migration starting point; special Java/Jackson
behaviour is implemented by the helper types in types.go.
"""
import re
import sys
from pathlib import Path

JAVA_ROOT = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(
    "/Users/panyoujie/develop/buykjzh/后台管理/bomaos-admin-api/src/main/java"
)
OUT = Path(sys.argv[2]) if len(sys.argv) > 2 else Path("internal/model/entities_generated.go")
SQL_DUMP = Path("/Users/panyoujie/develop/buykjzh/buykjzh_server.sql")

FIELD_RE = re.compile(
    r"(?P<anns>(?:\s*@\w+(?:\([^;{}]*?\))?\s*)*)"
    r"\s*private\s+(?:static\s+)?(?P<type>[\w.$]+(?:\s*<[^;]+?>)?(?:\[\])?)\s+"
    r"(?P<name>\w+)\s*(?:=[^;]+)?;",
    re.S,
)
TABLE_RE = re.compile(r'@TableName\s*\(\s*(?:value\s*=\s*)?"([^"]+)"')
CLASS_RE = re.compile(r"public\s+class\s+(\w+)")
PK_RE = re.compile(r"@TableId\s*\(([^)]*)\)")


def snake(name):
    out = []
    for i, ch in enumerate(name):
        if ch.isupper():
            if i and (name[i - 1].islower() or name[i - 1].isdigit()):
                out.append("_")
            out.append(ch.lower())
        else:
            out.append(ch)
    return "".join(out)


def go_type(jtype):
    jt = jtype.strip().replace("java.util.", "")
    nullable = True
    primitive = jt in ("int", "long", "boolean", "double", "float")
    if jt == "String":
        return "*string"
    if jt == "Integer":
        return "*int"
    if jt == "int":
        return "int"
    if jt == "Long":
        return "*int64"
    if jt == "long":
        return "int64"
    if jt == "BigDecimal":
        return "*Decimal"
    if jt == "Date" or jt == "java.util.Date":
        return "*Timestamp"
    if jt == "LocalDateTime":
        return "*LocalDateTime"
    if jt == "Boolean":
        return "*bool"
    if jt == "boolean":
        return "bool"
    if jt in ("Double", "Float"):
        return "*float64"
    if jt in ("double", "float"):
        return "float64"
    if jt == "Object":
        return "any"
    if jt == "Map<String,String>" or jt == "Map<String, String>":
        return "map[string]string"
    m = re.match(r"List<(.+)>", jt)
    if m:
        return "[]" + go_type(m.group(1)).lstrip("*")
    if jt.startswith("List<"):
        return "[]any"
    if jt and jt[0].isupper():
        return "*" + jt
    return "any"


DEFAULT_RE = re.compile(r"`(\w+)`[^\n]*?DEFAULT\s+('(?:[^']*)'|\w+(?:\([^)]*\))?)", re.I)


def load_defaults():
    result = {}
    if not SQL_DUMP.exists():
        return result
    current = None
    for line in SQL_DUMP.read_text(encoding="utf-8", errors="ignore").splitlines():
        m = re.match(r"CREATE TABLE `([^`]+)`", line)
        if m:
            current = m.group(1)
            continue
        if current is None:
            continue
        m = DEFAULT_RE.search(line)
        if not m:
            continue
        value = m.group(2).strip()
        if value.upper() == "NULL":
            continue
        if value.startswith("'") and value.endswith("'"):
            value = value[1:-1]
        result[(current, m.group(1))] = value
    return result


def generate():
    defaults = load_defaults()
    chunks = []
    names = []
    for file in sorted(JAVA_ROOT.rglob("*.java")):
        src = file.read_text(encoding="utf-8")
        tm = TABLE_RE.search(src)
        if not tm:
            continue
        cm = CLASS_RE.search(src)
        if not cm:
            continue
        cls = cm.group(1)
        table = tm.group(1)
        names.append(cls)
        body_start = src.find("{", cm.end())
        body = src[body_start:]
        # trim at the final closing brace
        body = body[: body.rfind("}")]
        fields = []
        for fm in FIELD_RE.finditer(body):
            anns = fm.group("anns")
            jtype = fm.group("type").strip()
            name = fm.group("name")
            if "serialVersionUID" in name or "static" in anns:
                continue
            if jtype in ("UserDetails",):
                continue
            gofield = name[0].upper() + name[1:]
            gtype = go_type(jtype)
            gorm = f"column:{snake(name)}"
            if "@TableField" in anns and "exist = false" in anns.replace(" ", "") or \
               "@TableField" in anns and "exist=false" in anns.replace(" ", ""):
                gorm = "->"
            elif "@TableField" in anns and "exist = false" in anns:
                gorm = "->"
            is_pk = False
            if "@TableId" in anns:
                is_pk = True
                if "AUTO" in anns:
                    gorm += ";primaryKey;autoIncrement"
                else:
                    gorm += ";primaryKey"
                if gtype.startswith("*"):
                    gtype = gtype[1:]
            if "exist" in anns and "false" in anns:
                # GORM read-only fields can be populated by JOIN aliases, but
                # slices/struct relations must stay ignored or schema parsing
                # tries to infer a foreign key.
                scalar_ptr = gtype in ("*string", "*int", "*int64", "*bool", "*float64",
                                       "*Decimal", "*Timestamp", "*DateOnly", "*LocalDateTime", "any")
                if gtype.startswith("[]") or gtype.startswith("map[") or (gtype.startswith("*") and not scalar_ptr):
                    gorm = "-"
                else:
                    gorm = "->"
            if name == "birthday":
                gtype = "*DateOnly"
            default_value = defaults.get((table, snake(name)))
            if default_value is not None and gorm != "-" and ";primaryKey" not in gorm:
                gorm += ";default:" + default_value
            fields.append((gofield, gtype, name, gorm))
        lines = [f"// {cls} mirrors {table}."]
        lines.append(f"type {cls} struct {{")
        used_types = set()
        for gofield, gtype, jsonname, gorm in fields:
            tag = f'gorm:"{gorm}" json:"{jsonname}"'
            lines.append(f"\t{gofield} {gtype} `{tag}`")
            for token in re.findall(r"[A-Za-z_][A-Za-z0-9_]*", gtype):
                used_types.add(token)
        lines.append("}")
        lines.append(f'func ({cls}) TableName() string {{ return "{table}" }}')
        chunks.append("\n".join(lines))
    header = '''// Code generated from the Java @TableName entities. DO NOT EDIT MANUALLY
// without also reviewing the corresponding Java class.
package model

'''
    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text(header + "\n\n".join(chunks) + "\n", encoding="utf-8")
    print(f"generated {len(names)} models -> {OUT}")
    print("classes:", ", ".join(names))


if __name__ == "__main__":
    generate()
