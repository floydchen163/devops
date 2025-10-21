package configdao

import (
	"devops/src/common"
	"devops/src/dao/commondao"
)

const ConfigTab = "config"

func Add(config *Config) (uint64, error) {
	db := commondao.GetPool().Table(ConfigTab)
	err := db.Create(config).Error
	if err != nil {
		return 0, err
	}
	return config.Id, nil
}

func LoadById(id uint64) (*Config, error) {
	db := commondao.GetPool().Table(ConfigTab)
	var config Config
	record := db.Where("id = ?", id).First(&config)
	err := record.Error
	if err != nil {
		return nil, err
	}

	if record.RowsAffected <= 0 {
		return nil, nil
	}
	return &config, nil
}

func LoadByIds(ids []uint64) ([]Config, error) {
	db := commondao.GetPool().Table(ConfigTab)
	var configs []Config
	record := db.Where("id in ?", ids).Find(&configs)
	err := record.Error
	if err != nil {
		return nil, err
	}

	if record.RowsAffected <= 0 {
		return nil, nil
	}
	return configs, nil
}

func LoadByName(name string) (*Config, error) {
	db := commondao.GetPool().Table(ConfigTab)
	var config Config
	record := db.Where("config_name = ?", name).Find(&config)
	err := record.Error
	if err != nil {
		return nil, err
	}

	if record.RowsAffected <= 0 {
		return nil, nil
	}
	return &config, nil
}

func Update(config *Config, selects ...string) (bool, error) {
	table := commondao.GetPool().Table(ConfigTab)
	if len(selects) > 0 {
		table = table.Select(selects)
	}
	err := table.Where("id=?", config.Id).UpdateColumns(config).Error
	if err != nil {
		return false, err
	}

	return true, nil
}

func Delete(id uint64) (bool, error) {
	db := commondao.GetPool().Table(ConfigTab)
	err := db.Exec("delete from "+ConfigTab+" where id = ?", id).Error
	if err != nil {
		return false, err
	}

	return true, nil
}

func GetAllConfig() ([]Config, error) {
	db := commondao.GetPool().Table(ConfigTab)
	var configs []Config
	record := db.Find(&configs)
	err := record.Error
	if err != nil {
		return nil, err
	}

	if record.RowsAffected <= 0 {
		return nil, nil
	}
	return configs, nil
}

func Search(name string, pageNo, pageSize int) (*common.Paginate, error) {
	db := commondao.GetPool().Table(ConfigTab)
	if name != "" {
		db = db.Where("config_name like ?", name+"%")
	}

	db = db.Select("id", "config_name", "config_desc", "is_parse_vals", "gmt_create", "gmt_modified")

	var count int64
	err := db.Count(&count).Error
	if err != nil {
		return nil, err
	}

	paginate := common.Paginate{
		PageNum:  pageNo,
		Total:    int(count),
		PageSize: pageSize,
	}

	var configList []Config
	db.Order("id desc")
	err = db.Scopes(commondao.PaginateHandler(&paginate)).Find(&configList).Error
	if err != nil {
		return nil, err
	}

	paginate.SetList(configList)
	return &paginate, nil
}
