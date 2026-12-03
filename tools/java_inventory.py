#!/usr/bin/env python3
"""Extract route, authority, and operation-log metadata from the Java source.

This is a Phase-0 migration utility. It is intentionally self-contained and
reads the Java project in read-only mode.
"""
import json
import re
import sys
from pathlib import Path

JAVA_ROOT = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(
    "/Users/panyoujie/develop/buykjzh/后台管理/bomaos-admin-api/src/main/java"
)
OUT = Path(sys.argv[2]) if len(sys.argv) > 2 else Path("testdata/java_routes.json")

MAPPING_ANNOTATIONS = {
    "GetMapping": "GET",
    "PostMapping": "POST",
    "PutMapping": "PUT",
    "DeleteMapping": "DELETE",
    "PatchMapping": "PATCH",
    "RequestMapping": None,
}

PUBLIC_EXACT = {
    "/api/login",
    "/api/member/member/login",
    "/api/member/member/sendEmailVerificationCode",
    "/api/product/product/list",
    "/api/product/product/listByClassifyId",
    "/api/product/product/get-hot-posts",
    "/api/product/classify/list",
    "/api/product/classify/all-list",
    "/api/content/article/list",
    "/api/settings/store-setting/current",
    "/api/settings/pay-config/enabled",
    "/api/marketing/agent-package/available",
    "/api/captcha",
    "/",
}
PUBLIC_PREFIX = {
    "/api/product/product/getByUniqueLink/",
    "/api/content/article/getById/",
    "/api/marketing/agent-package/getById/",
    "/api/payment/callback/",
    "/api/payment/recharge/callback/",
    "/api/payment/agent/callback/",
    "/api/file/",
    "/druid/",
    "/v3/api-docs",
    "/swagger-ui",
    "/swagger-resources/",
    "/webjars/",
    "/v2/api-docs",
}


def parse_annotations(src):
    """Return (start, end, name, args_text) for every Java annotation."""
    out = []
    i = 0
    n = len(src)
    while i < n:
        if src[i] != "@":
            i += 1
            continue
        # skip email addresses / annotations in strings approximately
        m = re.match(r"@([A-Za-z_][\w.]*)", src[i:])
        if not m:
            i += 1
            continue
        name = m.group(1)
        j = i + m.end()
        while j < n and src[j] in " \t\r\n":
            j += 1
        args = ""
        end = j
        if j < n and src[j] == "(":
            depth = 0
            k = j
            in_str = False
            esc = False
            while k < n:
                ch = src[k]
                if in_str:
                    if esc:
                        esc = False
                    elif ch == "\\":
                        esc = True
                    elif ch == '"':
                        in_str = False
                else:
                    if ch == '"':
                        in_str = True
                    elif ch == "(":
                        depth += 1
                    elif ch == ")":
                        depth -= 1
                        if depth == 0:
                            k += 1
                            break
                k += 1
            args = src[j + 1:k - 1]
            end = k
        out.append((i, end, name, args))
        i = end
    return out


def first_string(args):
    m = re.search(r'"([^"]*)"', args)
    return m.group(1) if m else ""


def all_strings(args):
    return re.findall(r'"([^"]*)"', args)


def mapping_path(args):
    if not args.strip():
        return ""
    # value = ... or bare first string
    m = re.search(r"(?:value\s*=\s*)?\{([^}]*)\}", args)
    if m and '"' in m.group(1):
        vals = all_strings(m.group(1))
        return vals[0] if vals else ""
    return first_string(args)


def mapping_methods(name, args):
    if name != "RequestMapping":
        return [MAPPING_ANNOTATIONS[name]]
    m = re.search(r"method\s*=\s*\{?([^})]*)\}?", args)
    if not m:
        return ["ANY"]
    vals = re.findall(r"RequestMethod\.([A-Z]+)", m.group(1))
    return vals or ["ANY"]


def authority_from(annotations):
    for _, _, name, args in annotations:
        if name == "PreAuthorize":
            m = re.search(r"hasAuthority\(\s*'([^']*)'\s*\)", args)
            if m:
                return m.group(1)
            m = re.search(r'hasAuthority\(\s*"([^"]*)"\s*\)', args)
            if m:
                return m.group(1)
    return ""


def operation_log_from(annotations, base_annotations):
    meta = {"present": False, "value": "", "module": "", "param": True, "result": True}
    for _, _, name, args in annotations:
        if name == "OperationLog":
            meta["present"] = True
            for key in ("value", "module"):
                m = re.search(key + r'\s*=\s*"([^"]*)"', args)
                if m:
                    meta[key] = m.group(1)
            if re.search(r"param\s*=\s*false", args):
                meta["param"] = False
            if re.search(r"result\s*=\s*false", args):
                meta["result"] = False
    if not meta["module"]:
        for _, _, name, args in base_annotations:
            if name == "OperationModule":
                m = re.search(r'"([^"]*)"', args)
                if m:
                    meta["module"] = m.group(1)
            elif name == "Api":
                m = re.search(r'tags\s*=\s*(?:\{[^}]*\})?"([^"]*)"', args)
                if m and not meta["module"]:
                    meta["module"] = m.group(1)
    if not meta["value"]:
        for _, _, name, args in annotations:
            if name == "ApiOperation":
                m = re.search(r'"([^"]*)"', args)
                if m:
                    meta["value"] = m.group(1)
    return meta


def is_public(path, method, authority):
    if authority:
        return False
    if method == "OPTIONS":
        return True
    if path in PUBLIC_EXACT:
        return True
    for prefix in PUBLIC_PREFIX:
        if not path.startswith(prefix):
            continue
        # Spring only permits GET /api/file/**; upload/delete routes are protected.
        if prefix == "/api/file/":
            if method == "GET" and path not in ("/api/file/page", "/api/file/list"):
                return True
            continue
        return True
    return False


def access_mode(path, method, authority, public):
    if public:
        return "public"
    if path in ("/api/file/page", "/api/file/list") and method == "GET":
        return "optional"
    return "authenticated"


def class_annotations_and_base(src, annotations):
    m = re.search(r"public\s+class\s+\w+", src)
    if not m:
        return [], ""
    cls_pos = m.start()
    before = [a for a in annotations if a[0] < cls_pos]
    # all annotations after the last field/import/package boundary; simply use
    # the annotations before the class that are not followed by another class
    base = ""
    for _, _, name, args in before:
        if name == "RequestMapping":
            base = mapping_path(args)
    return before, base


def method_blocks(src, annotations, class_start):
    """Yield (method_name, method_pos, annotations) for class methods."""
    pat = re.compile(
        r"(?m)^[ \t]*(?:public|protected|private)\s+(?:static\s+)?(?:final\s+)?"
        r"(?:<[^>]+>\s+)?[\w.$<>\[\], ?]+\s+(\w+)\s*\("
    )
    methods = []
    last = class_start
    for m in pat.finditer(src):
        name = m.group(1)
        if name in ("if", "for", "while", "switch", "catch", "return", "new"):
            continue
        anns = [a for a in annotations if last <= a[0] < m.start()]
        methods.append((name, m.start(), anns))
        last = m.start()
    return methods


def main():
    routes = []
    controllers = []
    for file in sorted(JAVA_ROOT.rglob("*Controller.java")):
        if file.name == "BaseController.java":
            continue
        src = file.read_text(encoding="utf-8")
        anns = parse_annotations(src)
        class_anns, base = class_annotations_and_base(src, anns)
        class_m = re.search(r"public\s+class\s+(\w+)", src)
        cls_pos = class_m.start() if class_m else 0
        methods = method_blocks(src, anns, cls_pos)
        controllers.append(str(file))
        for mname, mpos, manns in methods:
            for _, _, aname, aargs in manns:
                if aname not in MAPPING_ANNOTATIONS:
                    continue
                sub = mapping_path(aargs)
                full = (base.rstrip("/") + "/" + sub.lstrip("/")).rstrip("/") or "/"
                full = re.sub(r"/+", "/", full)
                authority = authority_from(manns)
                for hm in mapping_methods(aname, aargs):
                    public = is_public(full, hm, authority)
                    routes.append({
                        "controller": file.stem,
                        "javaClass": str(file.relative_to(JAVA_ROOT)).replace("/", ".")[:-5],
                        "javaMethod": mname,
                        "method": hm,
                        "path": full,
                        "authority": authority or "none",
                        "public": public,
                        "access": access_mode(full, hm, authority, public),
                        "operationLog": operation_log_from(manns, class_anns),
                    })
    routes.sort(key=lambda r: (r["path"], r["method"]))
    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text(json.dumps(routes, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"controllers={len(controllers)} routes={len(routes)}")
    print(f"authorities={len({r['authority'] for r in routes if r['authority'] != 'none'})}")
    print(f"public={sum(1 for r in routes if r['public'])}")
    print(f"wrote {OUT}")


if __name__ == "__main__":
    main()
