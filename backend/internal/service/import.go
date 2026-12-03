package service

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

const (
	importSheet       = "equipments"
	importHeaderRow   = 1
	maxImageBytes     = 2 * 1024 * 1024
	maxImagesTotal    = 20 * 1024 * 1024
	importCachePrefix = "pdm:import:"
)

var importHeaders = []string{
	"设备编号", "设备名称", "设备类型", "所属组织", "型号", "制造商", "投运日期",
	"位置", "产线", "额定功率kW", "额定转速rpm", "额定电压V", "额定电流A", "状态", "标签", "备注",
}

var requiredHeaders = []string{"设备编号", "设备名称", "设备类型", "所属组织"}

var equipmentTypeAlias = map[string]string{
	"PUMP": model.EquipmentTypePUMP, "泵": model.EquipmentTypePUMP,
	"MOTOR": model.EquipmentTypeMOTOR, "电机": model.EquipmentTypeMOTOR,
	"COMPRESSOR": model.EquipmentTypeCOMPRESSOR, "压缩机": model.EquipmentTypeCOMPRESSOR,
	"FAN": model.EquipmentTypeFAN, "风机": model.EquipmentTypeFAN,
	"OTHER": model.EquipmentTypeOTHER, "其他": model.EquipmentTypeOTHER,
}

var equipmentStatusAlias = map[string]string{
	"RUNNING": model.EquipmentStatusRunning, "运行": model.EquipmentStatusRunning,
	"STOPPED": model.EquipmentStatusStopped, "停机": model.EquipmentStatusStopped,
	"MAINTENANCE": model.EquipmentStatusMaintenance, "检修": model.EquipmentStatusMaintenance,
	"RETIRED": model.EquipmentStatusRetired, "退役": model.EquipmentStatusRetired,
}

type importPayload struct {
	Rows []model.EquipmentCreate `json:"rows"`
}

func (s *Service) ImportTemplate() ([]byte, *model.AppError) {
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", importSheet); err != nil {
		return nil, model.NewError(500, model.CodeInternal, "生成模板失败")
	}
	row := make([]any, len(importHeaders))
	for i, h := range importHeaders {
		row[i] = h
	}
	if err := f.SetSheetRow(importSheet, "A1", &row); err != nil {
		return nil, model.NewError(500, model.CodeInternal, "生成模板失败")
	}
	widths := map[string]float64{"A": 18, "B": 22, "C": 14, "D": 16, "E": 14, "F": 18, "G": 14, "H": 18, "I": 14, "J": 14, "K": 14, "L": 14, "M": 14, "N": 14, "O": 20, "P": 24}
	for col, w := range widths {
		_ = f.SetColWidth(importSheet, col, col, w)
	}
	if _, err := f.NewSheet("说明"); err != nil {
		return nil, model.NewError(500, model.CodeInternal, "生成模板失败")
	}
	notes := [][]any{
		{"字段", "说明"},
		{"设备编号", "必填；^[A-Z0-9][A-Z0-9-]{2,63}$；全局唯一"},
		{"设备名称", "必填"},
		{"设备类型", "必填；PUMP/MOTOR/COMPRESSOR/FAN/OTHER 或中文"},
		{"所属组织", "必填；组织 ID、编码或名称"},
		{"images/", "可选；按设备编号命名，jpg/png，单图 ≤2MB，总量 ≤20MB"},
	}
	for i, r := range notes {
		_ = f.SetSheetRow("说明", fmt.Sprintf("A%d", i+1), &r)
	}
	xlsx, err := f.WriteToBuffer()
	if err != nil {
		return nil, model.NewError(500, model.CodeInternal, "生成模板失败")
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(importSheet + ".xlsx")
	if err != nil {
		return nil, model.NewError(500, model.CodeInternal, "生成模板失败")
	}
	if _, err := w.Write(xlsx.Bytes()); err != nil {
		return nil, model.NewError(500, model.CodeInternal, "生成模板失败")
	}
	if _, err := zw.Create("images/"); err != nil {
		return nil, model.NewError(500, model.CodeInternal, "生成模板失败")
	}
	if err := zw.Close(); err != nil {
		return nil, model.NewError(500, model.CodeInternal, "生成模板失败")
	}
	return buf.Bytes(), nil
}

func (s *Service) ValidateImport(ctx context.Context, p *auth.Principal, filename string, data []byte) (model.ImportReport, *model.AppError) {
	if int64(len(data)) > s.Cfg.MaxUploadBytes {
		return model.ImportReport{}, &model.AppError{Status: 400, Code: model.CodeImportLimitExceeded,
			Message: "文件超过 50MB 或数据行超过 10000", Details: map[string]any{"maxBytes": s.Cfg.MaxUploadBytes, "maxRows": s.Cfg.MaxImportRows}}
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.ImportReport{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	zr, aerr := openImportZip(data)
	if aerr != nil {
		return model.ImportReport{}, aerr
	}
	xlsxData, imageEntries, aerr := inspectZip(zr)
	if aerr != nil {
		return model.ImportReport{}, aerr
	}
	rows, headers, aerr := readImportXLSX(xlsxData, s.Cfg.MaxImportRows)
	if aerr != nil {
		return model.ImportReport{}, aerr
	}
	resolved, payload, rowErrs := s.validateImportRows(ctx, sc, rows, headers)
	totalRows := len(payload) + countInvalidRows(rowErrs)
	if totalRows == 0 {
		totalRows = 0
	}
	validRows := len(payload)
	invalidRows := totalRows - validRows
	if invalidRows < 0 {
		invalidRows = 0
	}
	report := model.ImportReport{
		Status: model.ImportValidated, FileName: filename,
		TotalRows: totalRows, ValidRows: validRows, InvalidRows: invalidRows,
		Rows: rowErrs,
	}
	if report.Rows == nil {
		report.Rows = []model.ImportRowError{}
	}
	batchNo, aerr := newBatchNo()
	if aerr != nil {
		return model.ImportReport{}, aerr
	}
	report.BatchNo = batchNo
	report.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	payloadJSON, _ := json.Marshal(importPayload{Rows: resolved})
	reportJSON, _ := json.Marshal(report)
	sum := sha256.Sum256(data)
	batch := model.ImportBatch{
		BatchNo: batchNo, FileName: filename, FileSHA256: hex.EncodeToString(sum[:]),
		Status: model.ImportValidated, TotalRows: report.TotalRows,
		ValidRows: report.ValidRows, InvalidRows: report.InvalidRows,
		ReportJSON: string(reportJSON), PayloadJSON: string(payloadJSON),
		CreatedBy: p.UserID, OrgID: auditOrgFor(p, nil), Version: 1, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := s.Store.DB.WithContext(ctx).Create(&batch).Error; err != nil {
		return model.ImportReport{}, model.NewError(500, model.CodeInternal, "保存导入批次失败")
	}
	if len(imageEntries) > 0 {
		_ = s.extractImages(batchNo, imageEntries)
	}
	if s.Store.Cache != nil {
		_ = s.Store.Cache.Set(ctx, importCachePrefix+batchNo, string(reportJSON), 24*time.Hour)
	}
	return report, nil
}

func openImportZip(data []byte) (*zip.Reader, *model.AppError) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "文件必须为合法 zip 包", Details: map[string]any{"field": "file"}}
	}
	return zr, nil
}

// inspectZip enforces zip-slip, duplicate names, size and image magic limits.
func inspectZip(zr *zip.Reader) ([]byte, []*zip.File, *model.AppError) {
	seen := map[string]bool{}
	var xlsx []byte
	var images []*zip.File
	var imageBytes int64
	for _, f := range zr.File {
		name := f.Name
		if strings.Contains(name, "\\") || strings.Contains(name, "..") || strings.HasPrefix(name, "/") {
			return nil, nil, &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "zip 包含非法路径", Details: map[string]any{"field": "file", "value": name}}
		}
		if seen[name] {
			return nil, nil, &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "zip 包含重复文件", Details: map[string]any{"field": "file", "value": name}}
		}
		seen[name] = true
		if f.FileInfo().IsDir() {
			continue
		}
		if path.Base(name) == importSheet+".xlsx" {
			rc, err := f.Open()
			if err != nil {
				return nil, nil, model.NewError(500, model.CodeInternal, "读取 xlsx 失败")
			}
			b, err := io.ReadAll(io.LimitReader(rc, 30*1024*1024))
			_ = rc.Close()
			if err != nil {
				return nil, nil, model.NewError(500, model.CodeInternal, "读取 xlsx 失败")
			}
			xlsx = b
			continue
		}
		if strings.HasPrefix(name, "images/") {
			ext := strings.ToLower(path.Ext(name))
			if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
				return nil, nil, &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "图片仅支持 jpg/png", Details: map[string]any{"field": "file", "value": name}}
			}
			if f.UncompressedSize64 > maxImageBytes {
				return nil, nil, &model.AppError{Status: 400, Code: model.CodeImportLimitExceeded, Message: "单张图片不得超过 2MB", Details: map[string]any{"maxBytes": maxImageBytes, "value": name}}
			}
			imageBytes += int64(f.UncompressedSize64)
			images = append(images, f)
		}
	}
	if imageBytes > maxImagesTotal {
		return nil, nil, &model.AppError{Status: 400, Code: model.CodeImportLimitExceeded, Message: "图片总量不得超过 20MB", Details: map[string]any{"maxBytes": maxImagesTotal}}
	}
	if len(xlsx) == 0 {
		return nil, nil, &model.AppError{Status: 400, Code: model.CodeImportHeaderMissing, Message: "zip 中缺少 equipments.xlsx", Details: map[string]any{"sheet": importSheet, "rowNo": 1, "field": "equipments.xlsx"}}
	}
	for _, f := range images {
		rc, err := f.Open()
		if err != nil {
			return nil, nil, model.NewError(500, model.CodeInternal, "读取图片失败")
		}
		head := make([]byte, 8)
		n, _ := io.ReadFull(rc, head)
		_ = rc.Close()
		if !validImageMagic(head[:n]) {
			return nil, nil, &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "图片内容与扩展名不符", Details: map[string]any{"field": "file", "value": f.Name}}
		}
	}
	return xlsx, images, nil
}

func validImageMagic(head []byte) bool {
	if len(head) >= 3 && head[0] == 0xFF && head[1] == 0xD8 && head[2] == 0xFF {
		return true
	}
	if len(head) >= 8 && head[0] == 0x89 && head[1] == 'P' && head[2] == 'N' && head[3] == 'G' {
		return true
	}
	return false
}

// readImportXLSX streams the worksheet row by row and aborts as soon as the
// configured data-row limit is exceeded, instead of materialising the whole
// sheet with GetRows first (requirement §5.6 / review P2-3).
func readImportXLSX(data []byte, maxRows int) ([][]string, map[string]int, *model.AppError) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, nil, &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "xlsx 解析失败", Details: map[string]any{"field": "file"}}
	}
	defer f.Close()
	sheet := f.GetSheetName(0)
	if idx, err := f.GetSheetIndex(importSheet); err == nil && idx >= 0 {
		sheet = importSheet
	}
	iter, err := f.Rows(sheet)
	if err != nil {
		return nil, nil, &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "xlsx 读取失败", Details: map[string]any{"field": "file"}}
	}
	defer iter.Close()
	rows := make([][]string, 0, 128)
	for iter.Next() {
		row, err := iter.Columns()
		if err != nil {
			return nil, nil, &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "xlsx 读取失败", Details: map[string]any{"field": "file"}}
		}
		rows = append(rows, row)
		if maxRows > 0 && len(rows) > importHeaderRow+maxRows {
			return nil, nil, &model.AppError{Status: 400, Code: model.CodeImportLimitExceeded,
				Message: "数据行超过上限", Details: map[string]any{"maxRows": maxRows, "sheet": sheet}}
		}
	}
	if err := iter.Error(); err != nil {
		return nil, nil, &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "xlsx 读取失败", Details: map[string]any{"field": "file"}}
	}
	if len(rows) == 0 {
		return nil, nil, &model.AppError{Status: 400, Code: model.CodeImportHeaderMissing, Message: "缺少必需列「设备编号」", Details: map[string]any{"sheet": sheet, "rowNo": 1, "field": "设备编号"}}
	}
	headers := map[string]int{}
	for i, h := range rows[0] {
		h = strings.TrimSpace(strings.TrimPrefix(h, "\ufeff"))
		if h != "" {
			headers[h] = i
		}
	}
	for _, need := range requiredHeaders {
		if _, ok := headers[need]; !ok {
			return nil, nil, &model.AppError{Status: 400, Code: model.CodeImportHeaderMissing,
				Message: "缺少必需列「" + need + "」", Details: map[string]any{"sheet": sheet, "rowNo": importHeaderRow, "field": need}}
		}
	}
	return rows, headers, nil
}

func countInvalidRows(errs []model.ImportRowError) int {
	seen := map[int]bool{}
	for _, e := range errs {
		seen[e.RowNo] = true
	}
	return len(seen)
}

func (s *Service) validateImportRows(ctx context.Context, sc Scope, rows [][]string, headers map[string]int) ([]model.EquipmentCreate, []model.EquipmentCreate, []model.ImportRowError) {
	rowErrs := []model.ImportRowError{}
	type candidate struct {
		rowNo int
		in    model.EquipmentCreate
	}
	var candidates []candidate
	orgIndex := s.orgIndex(ctx, sc)
	if len(rows) > importHeaderRow {
		for idx, row := range rows[importHeaderRow:] {
			rowNo := importHeaderRow + idx + 1
			if isBlankRow(row) {
				continue
			}
			in := model.EquipmentCreate{
				Code:         cell(row, headers, "设备编号"),
				Name:         cell(row, headers, "设备名称"),
				Type:         normalizeType(cell(row, headers, "设备类型")),
				Model:        cell(row, headers, "型号"),
				Manufacturer: cell(row, headers, "制造商"),
				Location:     cell(row, headers, "位置"),
				Line:         cell(row, headers, "产线"),
				Remark:       cell(row, headers, "备注"),
				Status:       normalizeStatus(cell(row, headers, "状态")),
				Tags:         splitTags(cell(row, headers, "标签")),
			}
			if v := cell(row, headers, "投运日期"); v != "" {
				in.CommissionDate = &v
			}
			numericOK := true
			parseFloatField := func(header string, dest **float64) {
				v := cell(row, headers, header)
				if v == "" {
					return
				}
				f, err := strconv.ParseFloat(v, 64)
				if err != nil {
					rowErrs = append(rowErrs, model.ImportRowError{RowNo: rowNo, Sheet: importSheet, Field: header, Value: stringPtr(v), ErrorCode: model.CodeValidationFailed, Message: "数值格式不合法"})
					numericOK = false
					return
				}
				*dest = &f
			}
			parseFloatField("额定功率kW", &in.RatedPowerKw)
			parseFloatField("额定电压V", &in.RatedVoltageV)
			parseFloatField("额定电流A", &in.RatedCurrentA)
			if v := cell(row, headers, "额定转速rpm"); v != "" {
				n, err := strconv.Atoi(v)
				if err != nil {
					rowErrs = append(rowErrs, model.ImportRowError{RowNo: rowNo, Sheet: importSheet, Field: "额定转速rpm", Value: stringPtr(v), ErrorCode: model.CodeValidationFailed, Message: "整数格式不合法"})
					numericOK = false
				} else {
					in.RatedSpeedRpm = &n
				}
			}
			if !numericOK {
				continue
			}
			orgRaw := cell(row, headers, "所属组织")
			orgID, ok := orgIndex[strings.TrimSpace(orgRaw)]
			if !ok {
				rowErrs = append(rowErrs, model.ImportRowError{RowNo: rowNo, Sheet: importSheet, Field: "所属组织", Value: stringPtr(orgRaw), ErrorCode: model.CodeValidationFailed, Message: "所属组织不存在或不在数据范围内"})
				continue
			}
			in.OrgID = orgID.String()
			if aerr := validateEquipmentInput(&in); aerr != nil {
				field := chineseField(aerr)
				rowErrs = append(rowErrs, model.ImportRowError{RowNo: rowNo, Sheet: importSheet, Field: field, Value: stringPtr(cell(row, headers, field)), ErrorCode: aerr.Code, Message: aerr.Message})
				continue
			}
			candidates = append(candidates, candidate{rowNo: rowNo, in: in})
		}
	}
	// Within-file duplicates: keep the first occurrence, report subsequent rows.
	seen := map[string]int{}
	dedup := make([]candidate, 0, len(candidates))
	for _, c := range candidates {
		if prev, ok := seen[c.in.Code]; ok {
			rowErrs = append(rowErrs, model.ImportRowError{RowNo: c.rowNo, Sheet: importSheet, Field: "设备编号", Value: stringPtr(c.in.Code), ErrorCode: model.CodeDuplicated, Message: fmt.Sprintf("文件内设备编号重复（首次出现在第 %d 行）", prev)})
			continue
		}
		seen[c.in.Code] = c.rowNo
		dedup = append(dedup, c)
	}
	codes := make([]string, 0, len(dedup))
	for _, c := range dedup {
		codes = append(codes, c.in.Code)
	}
	existing := map[string]bool{}
	if len(codes) > 0 {
		var dbCodes []string
		if err := s.Store.DB.WithContext(ctx).Model(&model.Equipment{}).Where("code IN ?", codes).Pluck("code", &dbCodes).Error; err != nil {
			rowErrs = append(rowErrs, model.ImportRowError{RowNo: importHeaderRow + 1, Sheet: importSheet, Field: "设备编号", ErrorCode: model.CodeInternal, Message: "校验设备编号失败"})
		}
		for _, c := range dbCodes {
			existing[c] = true
		}
	}
	resolved := make([]model.EquipmentCreate, 0, len(dedup))
	for _, c := range dedup {
		if existing[c.in.Code] {
			rowErrs = append(rowErrs, model.ImportRowError{RowNo: c.rowNo, Sheet: importSheet, Field: "设备编号", Value: stringPtr(c.in.Code), ErrorCode: model.CodeDuplicated, Message: "设备编号已存在"})
			continue
		}
		resolved = append(resolved, c.in)
	}
	sort.Slice(rowErrs, func(i, j int) bool { return rowErrs[i].RowNo < rowErrs[j].RowNo })
	return resolved, append([]model.EquipmentCreate{}, resolved...), rowErrs
}

// validateImportRows returns (resolved, payload, errors) where both slices are
// identical; the second return exists for clarity of the two-phase contract.
func (s *Service) orgIndex(ctx context.Context, sc Scope) map[string]model.ID {
	idx := map[string]model.ID{}
	q := s.Store.DB.WithContext(ctx).Model(&model.OrgNode{})
	if !sc.All {
		q = q.Where("id IN ?", sc.OrgIDs)
	}
	var nodes []model.OrgNode
	if err := q.Find(&nodes).Error; err != nil {
		return idx
	}
	for _, n := range nodes {
		idx[n.ID.String()] = n.ID
		idx[n.Code] = n.ID
		idx[n.Name] = n.ID
	}
	return idx
}

func (s *Service) CommitImport(ctx context.Context, p *auth.Principal, batchNo string, m Meta) (model.ImportCommitResult, *model.AppError) {
	if strings.TrimSpace(batchNo) == "" {
		return model.ImportCommitResult{}, model.FieldError("batchNo", "REQUIRED", "batchNo 不能为空")
	}
	var batch model.ImportBatch
	err := s.Store.DB.WithContext(ctx).Where("batch_no = ?", batchNo).First(&batch).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ImportCommitResult{}, model.NotFound("导入批次不存在")
	}
	if err != nil {
		return model.ImportCommitResult{}, model.NewError(500, model.CodeInternal, "查询导入批次失败")
	}
	if !p.IsAdmin() && batch.CreatedBy != p.UserID {
		return model.ImportCommitResult{}, model.Forbidden("无权提交他人的导入批次")
	}
	if batch.Status == model.ImportCommitted {
		return idempotentResult(batch), nil
	}
	if batch.Status == model.ImportFailed || batch.InvalidRows > 0 {
		return model.ImportCommitResult{}, &model.AppError{Status: 400, Code: model.CodeImportHasErrors,
			Message: fmt.Sprintf("批次存在 %d 行错误，禁止提交", batch.InvalidRows), Details: map[string]any{"invalidRows": batch.InvalidRows}}
	}
	var payload importPayload
	if err := json.Unmarshal([]byte(batch.PayloadJSON), &payload); err != nil {
		return model.ImportCommitResult{}, model.NewError(500, model.CodeInternal, "导入批次数据损坏")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.ImportCommitResult{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	orgIdx := s.orgIndex(ctx, sc)
	var created []model.Equipment
	now := time.Now().UTC()
	err = s.Store.Tx(ctx, func(tx *gorm.DB) error {
		res := tx.Model(&model.ImportBatch{}).
			Where("id = ? AND status = ?", batch.ID, model.ImportValidated).
			Updates(map[string]any{"status": model.ImportCommitted, "committed_at": now, "updated_at": now, "version": gorm.Expr("version + 1")})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errAlreadyCommitted
		}
		for _, in := range payload.Rows {
			orgID, ok := orgIdx[in.OrgID]
			if !ok {
				return fmt.Errorf("org %s not in scope", in.OrgID)
			}
			var dup int64
			if err := tx.Model(&model.Equipment{}).Where("code = ?", in.Code).Count(&dup).Error; err != nil {
				return err
			}
			if dup > 0 {
				return errImportDuplicate
			}
			e := equipmentFromCreate(in, orgID)
			if err := tx.Create(&e).Error; err != nil {
				return err
			}
			created = append(created, e)
		}
		result := model.ImportCommitResult{BatchNo: batchNo, Status: model.ImportCommitted, Inserted: len(created), Skipped: 0, Idempotent: false}
		committed := now.Format(time.RFC3339)
		result.CommittedAt = &committed
		resultJSON, _ := json.Marshal(result)
		if err := tx.Model(&model.ImportBatch{}).Where("id = ?", batch.ID).Updates(map[string]any{"result_json": string(resultJSON)}).Error; err != nil {
			return err
		}
		m.Actor = p
		after := map[string]any{"batchNo": batchNo, "inserted": len(created), "codes": codesOf(created)}
		auditOrg := batch.OrgID
		if auditOrg == nil {
			auditOrg = auditOrgFor(p, orgIDsOf(created))
		}
		return writeAudit(tx, m, "EQUIPMENT_IMPORT_COMMIT", "import", batchNo, auditOrg, nil, after)
	})
	if err != nil {
		switch {
		case errors.Is(err, errAlreadyCommitted):
			var fresh model.ImportBatch
			if err := s.Store.DB.WithContext(ctx).Where("id = ?", batch.ID).First(&fresh).Error; err == nil {
				return idempotentResult(fresh), nil
			}
			return model.ImportCommitResult{}, model.NewError(500, model.CodeInternal, "导入提交状态异常")
		case errors.Is(err, errImportDuplicate):
			return model.ImportCommitResult{}, model.Duplicated("code", "设备编号已存在")
		case isDuplicate(err):
			return model.ImportCommitResult{}, model.Duplicated("code", "设备编号已存在")
		default:
			return model.ImportCommitResult{}, model.NewError(500, model.CodeInternal, "提交导入批次失败")
		}
	}
	committed := now.Format(time.RFC3339)
	return model.ImportCommitResult{BatchNo: batchNo, Status: model.ImportCommitted, Inserted: len(created), Skipped: 0, Idempotent: false, CommittedAt: &committed}, nil
}

var errAlreadyCommitted = errors.New("already committed")
var errImportDuplicate = errors.New("import duplicate")

func idempotentResult(batch model.ImportBatch) model.ImportCommitResult {
	out := model.ImportCommitResult{BatchNo: batch.BatchNo, Status: batch.Status, Inserted: 0, Skipped: batch.TotalRows, Idempotent: true}
	if batch.CommittedAt != nil {
		t := batch.CommittedAt.UTC().Format(time.RFC3339)
		out.CommittedAt = &t
	}
	return out
}

func codesOf(items []model.Equipment) []string {
	out := make([]string, 0, len(items))
	for _, e := range items {
		out = append(out, e.Code)
	}
	return out
}

func orgIDsOf(items []model.Equipment) []model.ID {
	out := make([]model.ID, 0, len(items))
	for _, e := range items {
		out = append(out, e.OrgID)
	}
	return out
}

func (s *Service) GetImportBatch(ctx context.Context, p *auth.Principal, batchNo string) (model.ImportReport, *model.AppError) {
	if s.Store.Cache != nil {
		if raw, err := s.Store.Cache.Get(ctx, importCachePrefix+batchNo); err == nil && raw != "" {
			var cached model.ImportReport
			if json.Unmarshal([]byte(raw), &cached) == nil {
				var batch model.ImportBatch
				if err := s.Store.DB.WithContext(ctx).Select("status", "created_by").Where("batch_no = ?", batchNo).First(&batch).Error; err == nil {
					if !p.IsAdmin() && batch.CreatedBy != p.UserID {
						return model.ImportReport{}, model.Forbidden("无权查看他人的导入批次")
					}
					cached.Status = batch.Status
					return cached, nil
				}
			}
		}
	}
	var batch model.ImportBatch
	err := s.Store.DB.WithContext(ctx).Where("batch_no = ?", batchNo).First(&batch).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ImportReport{}, model.NotFound("导入批次不存在")
	}
	if err != nil {
		return model.ImportReport{}, model.NewError(500, model.CodeInternal, "查询导入批次失败")
	}
	if !p.IsAdmin() && batch.CreatedBy != p.UserID {
		return model.ImportReport{}, model.Forbidden("无权查看他人的导入批次")
	}
	var report model.ImportReport
	if err := json.Unmarshal([]byte(batch.ReportJSON), &report); err != nil {
		return model.ImportReport{}, model.NewError(500, model.CodeInternal, "导入报告损坏")
	}
	report.Status = batch.Status
	return report, nil
}

func (s *Service) extractImages(batchNo string, files []*zip.File) error {
	dir := filepath.Join(s.Cfg.ImportDir, batchNo, "images")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, f := range files {
		rc, err := f.Open()
		if err != nil {
			return err
		}
		dst := filepath.Join(dir, filepath.Base(f.Name))
		w, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, err = io.Copy(w, io.LimitReader(rc, maxImageBytes))
		_ = w.Close()
		_ = rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func newBatchNo() (string, *model.AppError) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", model.NewError(500, model.CodeInternal, "生成批次号失败")
	}
	return hex.EncodeToString(buf), nil
}

func cell(row []string, headers map[string]int, name string) string {
	i, ok := headers[name]
	if !ok || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

func isBlankRow(row []string) bool {
	for _, v := range row {
		if strings.TrimSpace(v) != "" {
			return false
		}
	}
	return true
}

func normalizeType(v string) string {
	v = strings.TrimSpace(v)
	if x, ok := equipmentTypeAlias[strings.ToUpper(v)]; ok {
		return x
	}
	if x, ok := equipmentTypeAlias[v]; ok {
		return x
	}
	return v
}

func normalizeStatus(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	if x, ok := equipmentStatusAlias[strings.ToUpper(v)]; ok {
		return x
	}
	if x, ok := equipmentStatusAlias[v]; ok {
		return x
	}
	return v
}

func splitTags(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	parts := strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == '，' || r == ';' || r == '；' })
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func stringPtr(v string) *string { return &v }

func chineseField(aerr *model.AppError) string {
	if aerr.Details != nil {
		if f, ok := aerr.Details["field"].(string); ok {
			switch f {
			case "code":
				return "设备编号"
			case "name":
				return "设备名称"
			case "type":
				return "设备类型"
			case "orgId":
				return "所属组织"
			case "commissionDate":
				return "投运日期"
			case "status":
				return "状态"
			case "model":
				return "型号"
			case "manufacturer":
				return "制造商"
			case "location":
				return "位置"
			case "line":
				return "产线"
			case "remark":
				return "备注"
			}
			return f
		}
	}
	return "设备编号"
}
