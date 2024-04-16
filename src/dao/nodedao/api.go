package nodedao

import (
	"devops/src/common"
	"devops/src/dao/commondao"
	"devops/src/logger"
	"fmt"
	"gorm.io/gorm"
)

const (
	NodeTable = "node"
)

var (
	log = logger.GetInstance()
)

func CreateNode(node Node) (uint, error) {
	db := commondao.GetPool().Table(NodeTable)
	err := db.Create(&node).Error
	if err != nil {
		return 0, err
	}
	return node.Id, nil
}

func FetchNodeByUrl(url string) (*Node, error) {
	db := commondao.GetPool().Table(NodeTable)
	db.Where("url=?", url)

	var dbNode Node
	err := db.Find(&dbNode).Error
	if err != nil {
		return nil, err
	}

	return &dbNode, nil
}

func FetchNode(id uint) (*Node, error) {
	db := commondao.GetPool()
	nodeTable := db.Table(NodeTable)
	nodeTable.Where("id=?", id)
	var dbNode Node
	err := nodeTable.Find(&dbNode).Error
	if err != nil {
		return nil, err
	}

	return &dbNode, nil
}

func ExistsNode(id uint64) (bool, error) {
	var count int64
	db := commondao.GetPool()
	err := db.Table(NodeTable).Where("id=?", id).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func DeleteNode(id uint64) (bool, error) {
	db := commondao.GetPool()
	db.Exec("delete from node where id = ?", id)
	return true, nil
}

func UpdateNode(node Node, selects ...string) (bool, error) {
	db := commondao.GetPool().Table(NodeTable)
	if selects != nil && len(selects) > 0 {
		db = db.Select(selects)
	}

	err := db.UpdateColumns(node).Error
	if err != nil {
		return false, err
	}

	return true, nil
}

func Search(name string, serviceLineId uint, pageNo, pageSize int) (*common.Paginate, error) {
	db := commondao.GetPool().Table(NodeTable)
	whereClause := gorm.Expr("1=1")
	if name != "" {
		whereClause = gorm.Expr("? and (node_name like ? or ip like ?)", whereClause, "%"+name+"%", "%"+name+"%")
	}

	if serviceLineId != 0 {
		whereClause = gorm.Expr("? and service_line_id = ?", whereClause, serviceLineId)
	}

	db.Clauses(whereClause)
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

	var nodeList []Node
	db.Order("id desc")
	err = db.Scopes(commondao.PaginateHandler(&paginate)).Find(&nodeList).Error
	if err != nil {
		return nil, err
	}

	paginate.SetList(nodeList)
	return &paginate, nil
}

func FetchAllNodes() ([]Node, error) {
	db := commondao.GetPool().Table(NodeTable)
	var nodeList []Node
	err := db.Find(&nodeList).Error
	if err != nil {
		log.Error(fmt.Sprintf("fetch all node cause error:%v", err))
		return nil, err
	}

	return nodeList, nil
}

func FetchNodesByIds(ids []uint) ([]Node, error) {
	db := commondao.GetPool()
	tab := db.Table(NodeTable)
	var nodeList []Node
	err := tab.Where("id in ?", ids).Find(&nodeList).Error
	if err != nil {
		log.Error(fmt.Sprintf("fetch all node cause error:%v", err))
		return nil, err
	}

	return nodeList, nil
}

func FetchNodeMapByIds(ids []uint) (map[uint]Node, error) {
	nodes, err := FetchNodesByIds(ids)
	if err != nil {
		return nil, err
	}

	r := make(map[uint]Node, 0)
	if len(nodes) <= 0 {
		return r, nil
	}
	for i, n := range nodes {
		r[n.Id] = nodes[i]
	}
	return r, nil
}
