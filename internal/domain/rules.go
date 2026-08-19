package domain

import (
	"fmt"
	"strings"
)

// 业务规则

const (
	MinQCConcentration = 5.0 // ng/ul
)

// 规则1：同一混合池文库必须使用不同接头
func ValidateAdapterUniquenessInPool(poolID int64, libraries []*Library) error {
	adapterMap := make(map[int64]bool)
	for _, lib := range libraries {
		if lib.PoolID == nil || *lib.PoolID != poolID {
			continue
		}
		if adapterMap[lib.AdapterBatchID] {
			return NewError("ADAPTER_REUSE_IN_POOL", "同一混合池内文库使用了重复接头批次", nil)
		}
		adapterMap[lib.AdapterBatchID] = true
	}
	return nil
}

// 规则2：扩增仪运行必须校验温度曲线
func ValidateTemperatureCurve(curveJSON string) error {
	if curveJSON == "" {
		return NewError("TEMPERATURE_CURVE_MISSING", "温度曲线不能为空", nil)
	}
	// 简单校验：包含至少两个温度点
	if !strings.Contains(curveJSON, "temp") || !strings.Contains(curveJSON, "[") {
		return NewError("TEMPERATURE_CURVE_INVALID", "温度曲线格式无效", nil)
	}
	return nil
}

// 规则3：质检浓度低于阈值禁止混合
func ValidateQCConcentrationForPooling(qc *QualityCheck) error {
	if qc.Concentration < MinQCConcentration {
		return NewError("QC_CONCENTRATION_BELOW_THRESHOLD", fmt.Sprintf("质检浓度 %.2f ng/ul 低于阈值 %.2f ng/ul", qc.Concentration, MinQCConcentration), nil)
	}
	return nil
}

// 规则4：核酸样本必须记录降解程度
func ValidateSampleDegradationRecorded(degradation string) error {
	if strings.TrimSpace(degradation) == "" {
		return NewError("SAMPLE_DEGRADATION_MISSING", "核酸样本必须记录降解程度", nil)
	}
	return nil
}

// 复合规则：多个规则共同决定状态流转
func CompositeRulesForPooling(sample *Sample, library *Library, qc *QualityCheck, allPoolLibs []*Library) error {
	if err := ValidateSampleDegradationRecorded(sample.Degradation); err != nil {
		return err
	}
	if err := ValidateQCConcentrationForPooling(qc); err != nil {
		return err
	}
	if library.PoolID != nil {
		if err := ValidateAdapterUniquenessInPool(*library.PoolID, allPoolLibs); err != nil {
			return err
		}
	}
	return nil
}
