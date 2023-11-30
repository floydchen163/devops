package opssync

import (
	"devops/src/dao/nodedao"
	"sync"
)

var (
	syncMap = sync.Map{}
)

func GetSync(node nodedao.Node) Sync {
	var newNodeSync = &NodeSync{
		Node:     &node,
		syncFlag: true,
	}

	s, _ := syncMap.LoadOrStore(node.Id, newNodeSync)
	oldNewNodeSync := s.(*NodeSync)
	var syncObj Sync = oldNewNodeSync
	return syncObj
}

func RemoveSync(nodeId uint) bool {
	syncMap.Delete(nodeId)
	return true
}
