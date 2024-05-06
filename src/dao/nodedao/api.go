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
	db := commondao.GetPool().Table(NodeTable).Select(
		"node.id as Id, " +
			"node.node_name as NodeName, " +
			"node.ip as Ip, " +
			"node.url as Url, " +
			"node.status as Status, " +
			"node.container_running as ContainerRunning, " +
			"node.container_paused as ContainerPaused, " +
			"node.container_stop as ContainerStop, " +
			"node.images as Images, " +
			"node.kernel_version as KernelVersion, " +
			"node.cpus as Cpus, " +
			"node.memory_total as MemoryTotal, " +
			"node.server_version as ServerVersion, " +
			"node.gmt_create as GmtCreate, " +
			"node.gmt_modified as GmtModified")
	if serviceLineId != 0 {
		db = db.Joins("left join line_node on node.id=line_node.node_id")
	}
	whereClause := gorm.Expr("1=1")
	if name != "" {
		whereClause = gorm.Expr("? and (node.node_name like ? or node.ip like ?)", whereClause, "%"+name+"%", "%"+name+"%")
	}

	if serviceLineId != 0 {
		whereClause = gorm.Expr("? and line_node.line_id = ?", whereClause, serviceLineId)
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
	db.Order("node.id desc")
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
