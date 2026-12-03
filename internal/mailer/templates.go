package mailer

import (
	"fmt"
	"html"
)

// LoginCodeHTML ports templates/template_login_code.html.
func LoginCodeHTML(websiteName, websiteDomain, code string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="UTF-8"><title>【%s】登录/注册 验证码</title></head>
<body style="font-family:Arial,sans-serif;line-height:1.6;margin:0;padding:20px;background-color:#f9f9f9;color:#333;">
<div style="max-width:600px;margin:0 auto;background:#fff;padding:20px;border:1px solid #ddd;">
<div style="font-size:18px;font-weight:bold;margin-bottom:20px;">欢迎登录/注册 %s！</div>
<p>以下是你的验证码：</p>
<div style="font-size:24px;font-weight:bold;color:#000;margin:20px 0;">%s</div>
<p>30分钟内有效，请尽快完成验证。</p>
<p>如果不是您本人操作，请忽略此邮件。</p>
<div style="margin-top:20px;font-size:12px;color:#666;">祝您体验愉快！<br>
<a href="%s" style="color:#2696eb;text-decoration:none;" target="_blank">%s</a></div>
</div></body></html>`,
		html.EscapeString(websiteName), html.EscapeString(websiteName),
		html.EscapeString(code), html.EscapeString(websiteDomain), html.EscapeString(websiteDomain))
}

// OrderHTML ports templates/template_user_order.html.
func OrderHTML(storeName, email, orderID, createTime, productName, money, shippingType string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh"><head><meta charset="UTF-8"><title>%s - 订单发货</title></head>
<body style="font-family:Arial,sans-serif;margin:0;padding:0;background:#f6f6f6;">
<div style="max-width:600px;margin:auto;background:#fff;">
<div style="background:#FF7F3E;color:#fff;padding:10px;text-align:center;"><h2>订单确认 - %s</h2></div>
<div style="padding:20px;">
<p>亲爱的 %s,</p>
<p>感谢您在[%s]的购物。您的订单 [%s] 已确认并正在处理。</p>
<h3>订单详情:</h3>
<p><strong>订单号:</strong> %s</p>
<p><strong>下单日期:</strong> %s</p>
<h3>订单内容:</h3><p>%s</p>
<p><strong>总计:</strong> %s</p>
<p><strong>发货类型:</strong> %s</p>
<p>如果您有任何疑问或需要帮助，请联系我们的客户服务团队。</p>
</div>
<div style="background:#f2f2f2;color:#000;padding:10px;text-align:center;font-size:12px;">%s</div>
</div></body></html>`,
		html.EscapeString(storeName), html.EscapeString(storeName), html.EscapeString(email),
		html.EscapeString(storeName), html.EscapeString(orderID), html.EscapeString(orderID),
		html.EscapeString(createTime), html.EscapeString(productName), html.EscapeString(money),
		html.EscapeString(shippingType), html.EscapeString(storeName))
}
