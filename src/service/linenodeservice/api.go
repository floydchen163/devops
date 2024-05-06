package linenodeservice

import "devops/src/dao/linenode"

func Create(node linenode.LineNode) (uint, error) {
	return linenode.Create(node)
}

func BatchCreate(nodes []linenode.LineNode) (bool, error) {
	return linenode.BatchCreate(nodes)
}

func Delete(nodeId uint64) (bool, error) {
	return linenode.Delete(nodeId)
}

func FetchNodeLine(nodeIds []uint) ([]linenode.LineNode, error) {
	return linenode.FetchNodeLine(nodeIds)
}

func FetchNodeLineMap(nodeIds []uint) (map[uint][]uint, error) {
	return linenode.FetchNodeLineMap(nodeIds)
}

func DeleteByIds(ids []uint) (bool, error) {
	return linenode.DeleteByIds(ids)
}
