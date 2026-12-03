package router

import (
	"strings"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/handler"
)

// resolveHandler maps the Java controller/method pair to a Go handler. Generic
// CRUD actions are resolved by suffix; everything else has an explicit case so
// missing implementations are visible and testable.
func resolveHandler(h *handler.Handler, spec RouteSpec) gin.HandlerFunc {
	if spec.Controller == "CategoryController" || spec.Controller == "ProductCategoryController" {
		return h.CategoryDeprecated
	}
	if handlerFunc, ok := resolveResellerHandler(h, spec.HandlerKey); ok {
		return handlerFunc
	}
	if handlerFunc, ok := resolveIntegrationHandler(h, spec.HandlerKey); ok {
		return handlerFunc
	}
	if handlerFunc, ok := resolveIndexNowHandler(h, spec.HandlerKey); ok {
		return handlerFunc
	}
	switch spec.HandlerKey {
	case "MainController.login":
		return h.LoginAdmin
	case "MainController.userInfo":
		return h.AuthUser
	case "MainController.userMenu":
		return h.AuthMenu
	case "MainController.updateInfo":
		return h.UpdateAuthUser
	case "MainController.updatePassword":
		return h.UpdatePassword
	case "MainController.captcha":
		return h.CaptchaAdmin
	case "MainController.memberCaptcha":
		return h.MemberCaptcha
	case "UserController.add":
		return h.UserAdd
	case "UserController.update":
		return h.UserUpdate
	case "UserController.page":
		return h.UserPage
	case "UserController.list":
		return h.UserList
	case "UserController.resetPassword":
		return h.UserResetPassword
	case "UserController.resetPasswordBatch":
		return h.UserResetPasswordBatch
	case "UserController.updateStatusBatch":
		return h.UserStatusBatch
	case "UserController.existence":
		return h.UserExistence
	case "UserController.importBatch":
		return h.UserImport
	case "RoleController.save":
		return h.RoleSave
	case "RoleController.update":
		return h.RoleUpdate
	case "MenuController.add":
		return h.MenuAdd
	case "OrganizationController.add":
		return h.OrganizationAdd
	case "OrganizationController.update":
		return h.OrganizationUpdate
	case "DictionaryController.add":
		return h.DictionaryAdd
	case "DictionaryController.update":
		return h.DictionaryUpdate
	case "DictionaryDataController.add":
		return h.DictionaryDataAdd
	case "DictionaryDataController.update":
		return h.DictionaryDataUpdate
	case "RoleMenuController.list":
		return h.RoleMenuList
	case "RoleMenuController.update":
		return h.RoleMenuUpdate
	case "RoleMenuController.addRoleAuth":
		return h.RoleMenuAdd
	case "RoleMenuController.remove":
		return h.RoleMenuRemove
	case "EmailController.send":
		return h.EmailSend
	case "LoginRecordController.removeBatchAll":
		return h.DeleteAll("sys_login_record")
	case "OperationRecordController.removeBatchAll":
		return h.DeleteAll("sys_operation_record")
	case "PayConfigController.updateMobileStatus":
		return h.UpdateBoolField("sys_pay_config", "id", "id", "is_mobile")
	case "PayConfigController.updatePcStatus":
		return h.UpdateBoolField("sys_pay_config", "id", "id", "is_desktop")
	case "MemberController.login":
		return h.MemberLogin
	case "MemberController.sendEmailVerificationCode":
		return h.MemberSendEmailCode
	case "MemberController.memberInfo":
		return h.MemberInfo
	case "MemberController.updateMemberInfo":
		return h.MemberUpdateInfo
	case "MemberController.update":
		return h.MemberUpdate
	case "MemberController.updateStatus":
		return h.MemberState
	case "MemberController.invitePage":
		return h.MemberInvitePage
	case "MemberController.pageInvite":
		return h.MemberPageInvite
	case "MemberController.updateRechargeBalance":
		return h.MemberUpdateRechargeBalance
	case "MemberController.updateRebateMoney":
		return h.MemberUpdateRebateMoney
	case "MemberController.updateRebatePercentage":
		return h.MemberUpdateRebatePercentage
	case "OrdersController.myPage":
		return h.OrdersMyPage
	case "OrdersController.create":
		return h.OrdersCreate
	case "OrdersController.check":
		return h.OrdersCheck
	case "OrdersController.remind":
		return h.OrdersRemind
	case "OrdersController.delivery":
		return h.OrdersDelivery
	case "OrdersController.fillOrder":
		return h.OrdersFillOrder
	case "OrdersController.remove":
		return h.OrdersRemove
	case "OrdersController.batchRemove":
		return h.OrdersBatchRemove
	case "OrdersController.refund":
		return h.OrdersRefund
	case "OrdersController.clearUnpaid":
		return h.OrdersClearUnpaid
	case "OrdersController.clearSenveDaysOrder":
		return h.OrdersClearSevenDays
	case "RechargeRecordController.myPage":
		return h.RechargeMyPage
	case "RechargeRecordController.create":
		return h.RechargeCreate
	case "RechargeRecordController.check":
		return h.RechargeCheck
	case "RechargeRecordController.clearUnpaid":
		return h.RechargeClearUnpaid
	case "WithdrawRecordController.myPage":
		return h.WithdrawRecordMyPage
	case "WithdrawRecordController.createWithdraw":
		return h.WithdrawCreate
	case "WithdrawRecordController.transferMoney":
		return h.WithdrawTransfer
	case "WithdrawRecordController.finishWithdraw":
		return h.WithdrawFinish
	case "RebateRecordController.myPage":
		return h.RebateRecordMyPage
	case "MoneyRecordController.myPage":
		return h.MoneyRecordMyPage
	case "AgentOrdersController.create":
		return h.AgentOrdersCreate
	case "AgentOrdersController.clearUnpaid":
		return h.AgentOrdersClearUnpaid
	case "ProductController.listRel":
		return h.ProductListPublic
	case "ProductController.listByClassifyId":
		return h.ProductListByClassify
	case "ProductController.getByUniqueLink":
		return h.ProductGetByUniqueLink
	case "ProductController.getHotPosts":
		return h.ProductHot
	case "ClassifyController.listPublic":
		return h.ClassifyListPublic
	case "ClassifyController.listAll":
		return h.ClassifyAllList
	case "ArticleController.listCategoryArticles":
		return h.ArticleListPublic
	case "ArticleController.getById":
		return h.ArticleGetPublic
	case "StoreSettingController.current":
		return h.StoreSettingCurrent
	case "PayConfigController.enabled":
		return h.PayConfigEnabled
	case "AgentPackageController.available":
		return h.AgentPackageAvailable
	case "AgentPackageController.getPublic":
		return h.AgentPackageGetPublic
	case "VoucherController.page":
		return h.VoucherPage
	case "VoucherController.exchange":
		return h.VoucherExchange
	case "CardSecretController.save":
		return h.CardSecretSave
	case "CardSecretController.page":
		return h.CardSecretPage
	case "CardSecretController.screenSecretPage":
		return h.CardSecretScreenPage
	case "CardSecretController.pageRecycle":
		return h.CardSecretRecyclePage
	case "CardSecretController.allCardSecret":
		return h.CardSecretDeleteAll
	case "CardSecretController.throwCard":
		return h.CardSecretThrow
	case "CardSecretController.recoverCard":
		return h.CardSecretRecover
	case "CardSecretController.throwCardBatch":
		return h.CardSecretThrowBatch
	case "CardSecretController.recoverCardBatch":
		return h.CardSecretRecoverBatch
	case "CardSecretController.exportCardSecret":
		return h.CardSecretExport
	case "ProductController.batchCopyProduct":
		return h.ProductBatchCopy
	case "AnalysisController.getAnalysisData":
		return h.AnalysisData
	case "AnalysisController.getSaleroomList":
		return h.SaleroomList
	case "AnalysisController.memberRankingPage":
		return h.MemberRankingPage
	case "AnalysisController.productRankingPage":
		return h.ProductRankingPage
	case "AnalysisController.balanceRankingPage":
		return h.BalanceRankingPage
	case "CarouselController.publicList":
		return h.CarouselListPublic
	case "FileController.uploadConfig":
		return h.UploadConfig
	case "ProductController.save":
		return h.ProductAdd
	case "ProductController.update":
		return h.ProductUpdate
	case "ProductSkuController.config":
		return h.ProductSkuConfig
	case "ProductSkuController.saveConfig":
		return h.ProductSkuConfigSave
	case "ProductSkuController.list":
		return h.ProductSkuList
	case "AIController.polishProduct":
		return h.AIPolishProduct
	case "AIController.polishArticle":
		return h.AIPolishArticle
	case "AIController.polishSetting":
		return h.AIPolishSetting
	case "ArticleController.save":
		return h.ArticleAdd
	case "VoucherController.save":
		return h.VoucherAdd
	case "CouponController.save":
		return h.CouponAdd
	case "CouponController.update":
		return h.CouponUpdate
	case "ProductController.page":
		return h.ProductPage
	case "ProductController.list":
		return h.ProductListAdmin
	case "ClassifyController.page":
		return h.ClassifyPage
	case "ClassifyController.list":
		return h.ClassifyListAdmin
	case "UserController.get":
		return h.UserGetRel
	case "OrdersController.page":
		return h.OrdersPage
	case "OrdersController.list":
		return h.OrdersListAdmin
	case "UserFileController.page":
		return h.UserFilePage
	case "UserFileController.list":
		return h.UserFileList
	case "UserFileController.save":
		return h.UserFileAdd
	case "UserFileController.update":
		return h.UserFileUpdate
	case "UserFileController.remove":
		return h.UserFileRemove
	case "UserFileController.batchRemove":
		return h.UserFileBatchRemove
	case "MemberController.page":
		return h.MemberPage
	case "RechargeRecordController.page":
		return h.RechargeRecordPage
	case "AgentOrdersController.page":
		return h.AgentOrdersPage
	case "MoneyRecordController.page":
		return h.MoneyRecordPage
	case "RebateRecordController.page":
		return h.RebateRecordPage
	case "WithdrawRecordController.page":
		return h.WithdrawRecordPage
	case "CallbackController.alipay":
		return h.PaymentCallback("product", "alipay")
	case "CallbackController.epay":
		return h.PaymentCallback("product", "epay")
	case "CallbackController.xunhuNotifyUrl":
		return h.PaymentCallback("product", "xunhupay")
	case "CallbackController.cryptomus":
		return h.PaymentCallback("product", "cryptomus")
	case "CallbackController.epusdt":
		return h.PaymentCallback("product", "epusdt")
	case "CallbackController.tokenpay":
		return h.PaymentCallback("product", "tokenpay")
	case "RechargeCallbackController.alipay":
		return h.PaymentCallback("recharge", "alipay")
	case "RechargeCallbackController.epay":
		return h.PaymentCallback("recharge", "epay")
	case "RechargeCallbackController.xunhuNotifyUrl":
		return h.PaymentCallback("recharge", "xunhupay")
	case "RechargeCallbackController.cryptomus":
		return h.PaymentCallback("recharge", "cryptomus")
	case "RechargeCallbackController.epusdt":
		return h.PaymentCallback("recharge", "epusdt")
	case "RechargeCallbackController.tokenpay":
		return h.PaymentCallback("recharge", "tokenpay")
	case "AgentCallbackController.alipay":
		return h.PaymentCallback("agent", "alipay")
	case "AgentCallbackController.epay":
		return h.PaymentCallback("agent", "epay")
	case "AgentCallbackController.xunhuNotifyUrl":
		return h.PaymentCallback("agent", "xunhupay")
	case "AgentCallbackController.cryptomus":
		return h.PaymentCallback("agent", "cryptomus")
	case "AgentCallbackController.epusdt":
		return h.PaymentCallback("agent", "epusdt")
	case "AgentCallbackController.tokenpay":
		return h.PaymentCallback("agent", "tokenpay")
	case "FileController.preview":
		return h.Preview
	case "FileController.download":
		return h.Download
	case "FileController.thumbnail":
		return h.Thumbnail
	case "FileController.easyUpload":
		return h.PicUpload
	case "FileController.uploadEasy":
		return h.UploadEasy
	case "FileController.upload":
		return h.Upload
	case "FileController.uploadBase64":
		return h.UploadBase64
	case "FileController.remove":
		return h.RemoveFile
	case "FileController.batchRemove":
		return h.RemoveFileBatch
	case "FileController.page":
		return h.FilePage
	case "FileController.list":
		return h.FileList
	}

	if spec.Table != "" {
		switch {
		case strings.HasSuffix(spec.HandlerKey, ".page"):
			return h.Page(spec.Table)
		case strings.HasSuffix(spec.HandlerKey, ".list"):
			return h.List(spec.Table)
		case strings.HasSuffix(spec.HandlerKey, ".get"):
			return h.Get(spec.Table, spec.Param)
		case strings.HasSuffix(spec.HandlerKey, ".save"):
			return h.Add(spec.Table)
		case strings.HasSuffix(spec.HandlerKey, ".update"):
			return h.Update(spec.Table)
		case strings.HasSuffix(spec.HandlerKey, ".remove"):
			return h.Remove(spec.Table, spec.Param)
		case strings.HasSuffix(spec.HandlerKey, ".batchAdd"):
			return h.BatchAdd(spec.Table)
		case strings.HasSuffix(spec.HandlerKey, ".batchUpdate"):
			return h.BatchUpdate(spec.Table)
		case strings.HasSuffix(spec.HandlerKey, ".batchRemove"):
			return h.BatchRemove(spec.Table)
		case strings.HasSuffix(spec.HandlerKey, ".status"),
			strings.HasSuffix(spec.HandlerKey, ".updateStatus"):
			return h.StatusUpdate(spec.Table, spec.Param)
		}
	}
	return h.NotImplemented(spec.HandlerKey)
}
