package deploytimeconfigservice

import (
	"devops/src/common"
	"devops/src/dao/linedeploytimeconfigdao"
	"fmt"
	"time"
)

func AddLineDeployTimeConfig(deployTimeConfig *LineDeployTimeConfigVO) (uint64, error) {
	lineId := deployTimeConfig.LineId
	configs, err := linedeploytimeconfigdao.FetchTimeConfigByLineId(lineId)
	if err != nil {
		return 0, err
	}
	now := time.Now()
	if configs != nil {
		for _, config := range configs {
			if config.HasCrossTime(deployTimeConfig.WeekDay, deployTimeConfig.FromTime, deployTimeConfig.ToTime) {
				return 0, common.OpsError(fmt.Sprintf("时间与[%s-%s]重叠", config.FromTime, config.ToTime))
			}
		}
	}
	pojo := &linedeploytimeconfigdao.LineDeployTimeConfig{
		LineId:      lineId,
		FromTime:    deployTimeConfig.FromTime,
		ToTime:      deployTimeConfig.ToTime,
		WeekDay:     deployTimeConfig.WeekDay,
		GmtCreate:   &now,
		GmtModified: &now,
	}
	return linedeploytimeconfigdao.AddServiceLineDeployTimeConfig(pojo)
}

func DeleteLineDeployTimeConfig(id uint64) (bool, error) {
	return linedeploytimeconfigdao.DeleteById(id)
}

func FetchTimeConfigByLineId(lineId uint64) ([]LineDeployTimeConfigVO, error) {
	configs, err := linedeploytimeconfigdao.FetchTimeConfigByLineId(lineId)
	if err != nil {
		return nil, err
	}
	var result []LineDeployTimeConfigVO
	for _, config := range configs {
		result = append(result, LineDeployTimeConfigVO{
			Id:          config.Id,
			LineId:      config.LineId,
			FromTime:    config.FromTime,
			ToTime:      config.ToTime,
			WeekDay:     config.WeekDay,
			GmtModified: config.GmtModified.Format(common.DefaultMillTimeFormat),
		})
	}

	return result, nil
}

func FetchTimeConfigWeekMap(lineId uint64) (map[int]*[]LineDeployTimeConfigVO, error) {
	configs, err := FetchTimeConfigByLineId(lineId)
	if err != nil {
		return nil, err
	}

	var result = make(map[int]*[]LineDeployTimeConfigVO, 0)
	if len(configs) == 0 {
		return result, nil
	}

	for _, config := range configs {
		list, exists := result[config.WeekDay]
		if !exists {
			list = &[]LineDeployTimeConfigVO{}
			result[config.WeekDay] = list
		}

		*list = append(*list, config)
	}

	return result, nil
}
