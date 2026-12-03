#!/usr/bin/env python3
"""Generate the Go route specification table from testdata/java_routes.json.

Every Java route becomes one RouteSpec. Handlers are resolved in router.go by
HandlerKey (controller.method), so this file is the single source of truth for
method/path/authority parity.
"""
import json
import re
import sys
from pathlib import Path

SRC = Path(sys.argv[1]) if len(sys.argv) > 1 else Path("testdata/java_routes.json")
OUT = Path(sys.argv[2]) if len(sys.argv) > 2 else Path("internal/router/routes_generated.go")

TABLE_BY_CONTROLLER = {
    "PayConfigController": "sys_pay_config",
    "StoreSettingController": "sys_store_setting",
    "MemberController": "sys_member",
    "MemberRelationController": "sys_member_relation",
    "RebateRecordController": "sys_rebate_record",
    "WithdrawRecordController": "sys_withdraw_record",
    "AgentOrdersController": "sys_agent_orders",
    "MoneyRecordController": "sys_money_record",
    "OrdersController": "sys_orders",
    "RechargeRecordController": "sys_recharge_record",
    "ArticleCategoryController": "sys_article_category",
    "ArticleController": "sys_article",
    "CardSecretController": "sys_card_secret",
    "CategoryController": "sys_category",
    "ClassifyController": "sys_classify",
    "ProductCategoryController": "sys_product_category",
    "ProductController": "sys_product",
    "AgentCallbackController": "",
    "CallbackController": "",
    "RechargeCallbackController": "",
    "DictionaryController": "sys_dictionary",
    "DictionaryDataController": "sys_dictionary_data",
    "EmailController": "sys_email_record",
    "FileController": "sys_file_record",
    "LoginRecordController": "sys_login_record",
    "MainController": "",
    "MenuController": "sys_menu",
    "OperationRecordController": "sys_operation_record",
    "OrganizationController": "sys_organization",
    "RoleController": "sys_role",
    "RoleMenuController": "sys_role_menu",
    "UserController": "sys_user",
    "UserFileController": "sys_user_file",
    "AgentPackageController": "sys_agent_package",
    "CouponController": "sys_coupon",
    "ProductAgentPriceController": "sys_product_agent_price",
    "VoucherController": "sys_voucher",
    "AnalysisController": "",
}


def go_path(path):
    # {name:.+} -> :name, {name} -> :name
    path = re.sub(r"\{([^}:]+):\.\+\}", r":\1", path)
    path = re.sub(r"\{([^}]+)\}", r":\1", path)
    return path


def param_name(path):
    m = re.search(r"\{([^}:]+)(?::[^}]*)?\}", path)
    return m.group(1) if m else "id"


def handler_key(controller, method, path, java_method):
    if path.endswith("/batch"):
        if method == "POST":
            return controller + ".batchAdd"
        if method == "PUT":
            return controller + ".batchUpdate"
        if method == "DELETE":
            return controller + ".batchRemove"
    return controller + "." + java_method


def access_const(access):
    return {"public": "AccessPublic", "optional": "AccessOptional"}.get(access, "AccessAuth")


def main():
    routes = json.loads(SRC.read_text(encoding="utf-8"))
    lines = [
        "// Code generated from testdata/java_routes.json. DO NOT EDIT.",
        "package router",
        "",
        "var generatedSpecs = []RouteSpec{",
    ]
    for r in sorted(routes, key=lambda x: (x["path"], x["method"])):
        op = r.get("operationLog") or {}
        table = TABLE_BY_CONTROLLER.get(r["controller"], "")
        lines.append(
            "\t{"
            f'Method: "{r["method"]}", '
            f'Path: "{go_path(r["path"])}", '
            f'OriginalPath: "{r["path"]}", '
            f'Authority: {json.dumps("" if r["authority"] == "none" else r["authority"], ensure_ascii=False)}, '
            f'Access: {access_const(r["access"])}, '
            f'Controller: "{r["controller"]}", '
            f'JavaClass: "{r["javaClass"]}", '
            f'JavaMethod: "{r["javaMethod"]}", '
            f'HandlerKey: "{handler_key(r["controller"], r["method"], r["path"], r["javaMethod"])}", '
            f'Table: "{table}", '
            f'Param: "{param_name(r["path"])}", '
            f'Module: {json.dumps(op.get("module", ""), ensure_ascii=False)}, '
            f'Description: {json.dumps(op.get("value", ""), ensure_ascii=False)}, '
            f'OpLog: {str(bool(op.get("present"))).lower()}, '
            f'ParamLog: {str(bool(op.get("param", True))).lower()}, '
            f'ResultLog: {str(bool(op.get("result", True))).lower()}, '
            "},"
        )
    lines.append("}")
    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(f"generated {len(routes)} route specs -> {OUT}")


if __name__ == "__main__":
    main()
