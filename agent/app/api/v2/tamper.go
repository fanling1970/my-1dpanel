package v2

import (
	"github.com/1Panel-dev/1Panel/agent/app/api/v2/helper"
	"github.com/1Panel-dev/1Panel/agent/app/dto"
	"github.com/gin-gonic/gin"
)

// @Tags Tamper
// @Summary Page tamper rules
// @Param request body dto.TamperSearch true "request"
// @Success 200 {object} dto.PageResult
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /tamper/search [post]
func (b *BaseApi) PageTamper(c *gin.Context) {
	var req dto.TamperSearch
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	total, items, err := tamperService.Page(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, dto.PageResult{Total: total, Items: items})
}

// @Tags Tamper
// @Summary List websites for tamper rule
// @Success 200 {array} dto.TamperWebsiteOption
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /tamper/websites [get]
func (b *BaseApi) TamperWebsites(c *gin.Context) {
	options, err := tamperService.Websites()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, options)
}

// @Tags Tamper
// @Summary Create tamper rule
// @Param request body dto.TamperCreate true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /tamper [post]
func (b *BaseApi) CreateTamper(c *gin.Context) {
	var req dto.TamperCreate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := tamperService.Create(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

// @Tags Tamper
// @Summary Update tamper rule
// @Param request body dto.TamperUpdate true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /tamper/update [post]
func (b *BaseApi) UpdateTamper(c *gin.Context) {
	var req dto.TamperUpdate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := tamperService.Update(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

// @Tags Tamper
// @Summary Delete tamper rule
// @Param request body dto.TamperOperate true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /tamper/del [post]
func (b *BaseApi) DeleteTamper(c *gin.Context) {
	var req dto.TamperOperate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := tamperService.Delete(req.ID); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

// @Tags Tamper
// @Summary Scan tamper rule now
// @Param request body dto.TamperOperate true "request"
// @Success 200 {object} dto.TamperDTO
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /tamper/scan [post]
func (b *BaseApi) ScanTamper(c *gin.Context) {
	var req dto.TamperOperate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	item, err := tamperService.Scan(req.ID)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, item)
}

// @Tags Tamper
// @Summary Preview restore changes
// @Param request body dto.TamperOperate true "request"
// @Success 200 {object} dto.TamperPreview
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /tamper/restore/preview [post]
func (b *BaseApi) PreviewTamperRestore(c *gin.Context) {
	var req dto.TamperOperate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	preview, err := tamperService.PreviewRestore(req.ID)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, preview)
}

// @Tags Tamper
// @Summary Restore tampered files
// @Param request body dto.TamperOperate true "request"
// @Success 200 {object} dto.TamperRestoreResult
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /tamper/restore [post]
func (b *BaseApi) RestoreTamper(c *gin.Context) {
	var req dto.TamperOperate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	result, err := tamperService.Restore(req.ID)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, result)
}

// @Tags Tamper
// @Summary Get tamper backup usage
// @Success 200 {object} dto.TamperUsage
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /tamper/usage [post]
func (b *BaseApi) TamperUsage(c *gin.Context) {
	usage, err := tamperService.Usage()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, usage)
}

// @Tags Tamper
// @Summary Update tamper backup limit
// @Param request body dto.TamperLimitUpdate true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /tamper/limit [post]
func (b *BaseApi) UpdateTamperLimit(c *gin.Context) {
	var req dto.TamperLimitUpdate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := tamperService.UpdateLimit(req.LimitMB); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

// @Tags Tamper
// @Summary Page tamper records
// @Param request body dto.TamperRecordSearch true "request"
// @Success 200 {object} dto.PageResult
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /tamper/records [post]
func (b *BaseApi) PageTamperRecords(c *gin.Context) {
	var req dto.TamperRecordSearch
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	total, items, err := tamperService.PageRecords(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, dto.PageResult{Total: total, Items: items})
}
