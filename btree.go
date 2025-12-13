package main

import "encoding/binary"

type BTree struct{}

// nodeLookupLE performs a binary search on the BNode to find the index of the
// largest key less than or equal to the given key.
// It returns the index of the found key, or the index where the key would be inserted.
func nodeLookupLE(node BNode, key []byte) uint16 {
	panic("not implemented")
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
	for i := uint16(0); i < n; i++ {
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
