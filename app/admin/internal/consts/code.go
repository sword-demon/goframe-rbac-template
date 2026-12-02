package consts

import "github.com/gogf/gf/v2/errors/gcode"

// BizCode is a stable business error code with an HTTP status.
type BizCode struct {
	num     int
	key     string
	status  int
	message string
}

func NewBizCode(num int, key string, status int, message string) BizCode {
	return BizCode{num: num, key: key, status: status, message: message}
}

func (c BizCode) Code() int           { return c.num }
func (c BizCode) Message() string     { return c.message }
func (c BizCode) Detail() interface{} { return c.key }
func (c BizCode) Key() string         { return c.key }
func (c BizCode) HTTPStatus() int     { return c.status }

var _ gcode.Code = BizCode{}

var (
	CodeOK                 = NewBizCode(0, "OK", 200, "OK")
	CodeInvalidCredentials = NewBizCode(10001, "AUTH_INVALID_CREDENTIALS", 401, "用户名或密码错误")
	CodeAccountLocked      = NewBizCode(10002, "AUTH_ACCOUNT_LOCKED", 423, "账号已锁定，请稍后再试")
	CodeAccountDisabled    = NewBizCode(10003, "AUTH_ACCOUNT_DISABLED", 403, "账号已禁用")
	CodeTokenInvalid       = NewBizCode(10004, "AUTH_TOKEN_INVALID", 401, "登录状态无效")
	CodeTokenExpired       = NewBizCode(10005, "AUTH_TOKEN_EXPIRED", 401, "登录状态已过期")
	CodeRefreshReuse       = NewBizCode(10006, "AUTH_REFRESH_REUSE", 401, "检测到令牌重放")
	CodePasswordChange     = NewBizCode(10007, "AUTH_PASSWORD_CHANGE_REQUIRED", 403, "请先修改初始密码")
	CodeOriginInvalid      = NewBizCode(10008, "AUTH_ORIGIN_INVALID", 403, "请求来源无效")
	CodeForbidden          = NewBizCode(20001, "RBAC_PERMISSION_DENIED", 403, "无权执行该操作")
	CodeNotFound           = NewBizCode(30001, "RESOURCE_NOT_FOUND", 404, "资源不存在")
	CodeConflict           = NewBizCode(30002, "RESOURCE_CONFLICT", 409, "资源状态冲突")
	CodeDictTypeInUse      = NewBizCode(30003, "RBAC_DICT_TYPE_IN_USE", 409, "字典类型下仍有字典项")
	CodeConfigBuiltin      = NewBizCode(30004, "RBAC_CONFIG_BUILTIN", 409, "内置参数不可删除")
	CodeRankInUse          = NewBizCode(30005, "RBAC_RANK_IN_USE", 409, "职级仍被用户引用")
	CodePostInUse          = NewBizCode(30006, "RBAC_POST_IN_USE", 409, "岗位仍被用户引用")
	CodeTreeHasChildren    = NewBizCode(30007, "RBAC_TREE_HAS_CHILDREN", 409, "存在子节点，不能删除")
	CodeBadRequest         = NewBizCode(40001, "REQUEST_INVALID", 400, "请求格式错误")
	CodeValidationFailed   = NewBizCode(40002, "REQUEST_VALIDATION_FAILED", 422, "参数校验失败")
	CodeInvalidConfigValue = NewBizCode(40003, "VALIDATION_INVALID_CONFIG_VALUE", 422, "参数值不符合声明的类型")
	CodeTreeCycle          = NewBizCode(40004, "VALIDATION_TREE_CYCLE", 422, "不能把节点挂到自己的子树下")
	CodeImportRows         = NewBizCode(40005, "VALIDATION_IMPORT_ROWS", 422, "导入数据超出限制")
	CodeExportRows         = NewBizCode(40006, "VALIDATION_EXPORT_ROWS", 422, "导出数据超出限制")
	CodeBatchSize          = NewBizCode(40007, "VALIDATION_BATCH_SIZE", 422, "批量操作超出限制")
	CodeRateLimited        = NewBizCode(42901, "AUTH_RATE_LIMITED", 429, "请求过于频繁")
	CodeInternalError      = NewBizCode(50001, "SYSTEM_INTERNAL_ERROR", 500, "内部错误")
	CodeDatabaseError      = NewBizCode(50002, "SYSTEM_DATABASE_ERROR", 500, "数据操作失败")
)
