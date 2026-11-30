// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDictItem is the golang structure of table sys_dict_item for DAO operations like Where/Data.
type SysDictItem struct {
	g.Meta    `orm:"table:sys_dict_item, do:true"`
	Id        any         //
	TypeId    any         //
	Label     any         //
	Value     any         //
	Sort      any         //
	TagColor  any         //
	IsDefault any         //
	Status    any         //
	Remark    any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
	DeletedAt any         //
}
