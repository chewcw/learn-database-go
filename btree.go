package main

import (
	"bytes"
	"encoding/binary"
)

const (
	BTREE_PAGE_SIZE = 4096 // size of a B-Tree page in bytes, 1 node = 1 page = 1 disk read/write
)

type BTree struct{}

func (tree *BTree) new(node BNode) uint64 {
	panic("not implemented")
}

// nodeLookupLE performs a binary search on the BNode to find the index of the
// largest key less than or equal to the given key.
// It returns the index of the found key.
func nodeLookupLE(node BNode, key []byte) uint16 {
	nkeys := node.nkeys()
	found := uint16(0)
	// The first key is always less than or equal to the parent node,
	// so we need to start from 1
	for i := uint16(1); i < nkeys; i++ {
		if bytes.Compare(node.getKey(i), key) <= 0 {
			found = i
		} else {
			break
		}
	}
	return found
}

// insertKeyToLeaf inserts a key-value pair into a leaf BNode at the specified index,
// the index is found using nodeLookupLE.
// this function uses copy-on-write semantics, creating a new node with the inserted
// key-value pair, and leaving the old node unchanged.
func insertKeyToLeaf(newNode BNode, oldNode BNode, idx uint16, key, value []byte) {
	newNode.setHeader(BNODE_LEAF, oldNode.nkeys()+1)                   // we are adding a new key-value pair
	nodeAppendRange(newNode, oldNode, 0, 0, idx)                       // copy key-values before idx
	nodeAppendKV(newNode, idx, 0, key, value)                          // insert new key-value pair
	nodeAppendRange(newNode, oldNode, idx+1, idx, oldNode.nkeys()-idx) // copy key-values after idx
}

// nodeAppendRange appends a range of key-value pairs from oldNode to newNode
// starting from srcOld index to dstNew index, for n key-value pairs.
func nodeAppendRange(newNode BNode, oldNode BNode, dstNew uint16, srcOld uint16, n uint16) {
	for i := range n {
		ptr := oldNode.getPtr(srcOld + i)
		kvPos := oldNode.kvPos(srcOld + i)
		keyLen := binary.LittleEndian.Uint16(oldNode[kvPos:])
		valLen := binary.LittleEndian.Uint16(oldNode[kvPos+KV_HEADER_KEY_LEN_SIZE:])
		key := oldNode[kvPos+KV_HEADER_SIZE : kvPos+KV_HEADER_SIZE+keyLen]
		val := oldNode[kvPos+KV_HEADER_SIZE+keyLen : kvPos+KV_HEADER_SIZE+keyLen+valLen]
		nodeAppendKV(newNode, dstNew+i, ptr, key, val)
	}
}

// nodeAppendKV appends a new key-value pair to the BNode at the position
func nodeAppendKV(newNode BNode, idx uint16, ptr uint64, key, val []byte) {
	newNode.setPtr(idx, ptr)
	kvPos := newNode.kvPos(idx)
	keyLen := uint16(len(key))
	valLen := uint16(len(val))
	binary.LittleEndian.PutUint16(newNode[kvPos:], keyLen)                              // set key length
	binary.LittleEndian.PutUint16(newNode[kvPos+KV_HEADER_KEY_LEN_SIZE:], valLen)       // set value length
	copy(newNode[kvPos+KV_HEADER_SIZE:], key)                                           // copy the key to the node
	copy(newNode[kvPos+KV_HEADER_SIZE+keyLen:], val)                                    // copy the value to the node
	newNode.setEndOffset(idx+1, newNode.getEndOffset(idx)+KV_HEADER_SIZE+keyLen+valLen) // update offset for next kv
}

// nodeReplaceChildN replaces the oldNode child at idx in newNode with newNode,
// and appends any additional children provided.
// This function only applicable for internal nodes.
// It uses copy-on-write (COW) semantics, creating a new node with the replaced child,
// and leaving the old node unchanged.
func nodeReplaceChildN(tree *BTree, newNode BNode, oldNode BNode, idx uint16, children ...BNode) {
	numberOfChildren := uint16(len(children))
	newNode.setHeader(BNODE_NODE, oldNode.nkeys()+numberOfChildren-1)
	nodeAppendRange(newNode, oldNode, 0, 0, idx)
	for i, node := range children {
		nodeAppendKV(newNode, idx+uint16(i), tree.new(node), node.getKey(0), nil)
	}
	nodeAppendRange(newNode, oldNode, idx+numberOfChildren, idx+1, oldNode.nkeys()-idx-1)
}

// nodeSplit2 splits the oldNode into two nodes: leftNode and rightNode
// making sure the rightNode always fit on a page
func nodeSplit2(leftNode BNode, rightNode BNode, oldNode BNode) {
	panic("not implemented")
}

// nodeSplit3 splits the oldNode into three nodes and returns the number of nodes and the nodes themselves
func nodeSplit3(oldNode BNode) (uint16, [3]BNode) {
	if oldNode.nBytes() <= BTREE_PAGE_SIZE {
		return 1, [3]BNode{oldNode, nil, nil} // no split needed
	}
	leftNode := make(BNode, BTREE_PAGE_SIZE*2) // allocate more than enough space because it may need to be splited again
	rightNode := make(BNode, BTREE_PAGE_SIZE)  // from nodeSplit2 we are sure right node always fit on a page, so only allocate one page size
	nodeSplit2(leftNode, rightNode, oldNode)
	if leftNode.nBytes() <= BTREE_PAGE_SIZE {
		return 2, [3]BNode{leftNode, rightNode, nil}
	}
	leftOfLeftNode := make(BNode, BTREE_PAGE_SIZE)
	middleNode := make(BNode, BTREE_PAGE_SIZE)
	nodeSplit2(leftOfLeftNode, middleNode, leftNode)
	return 3, [3]BNode{leftOfLeftNode, middleNode, rightNode}
}
