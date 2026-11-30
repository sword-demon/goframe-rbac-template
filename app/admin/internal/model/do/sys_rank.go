// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRank is the golang structure of table sys_rank for DAO operations like Where/Data.
type SysRank struct {
	g.Meta    `orm:"table:sys_rank, do:true"`
	Id        any         //
	Code      any         //
	Name      any         //
	Sort      any         //
	Status    any         //
	Remark    any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
	DeletedAt any         //
}
