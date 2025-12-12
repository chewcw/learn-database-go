package main

import "encoding/binary"

const (
	BNODE_NODE = 1 // internal node
	BNODE_LEAF = 2 // leaf node

	HEADER_SIZE = 4 // header size in bytes (type + nkeys)
)

// BNode represents a node in a B-Tree, stored as a byte slice.
// The structure of a BNode is as follows:
// ```
// Header [type (2 bytes)]
// Header [nkeys (2 bytes)]
// pointers (nkeys * 8 bytes)
// offsets (nkeys * 2 bytes)
// key-values (variable size) - See key value pair structure below
// ```

// Each key value pair is stored as:
// ```
// key length (2 bytes)
// value length (2 bytes)
// key (variable size)
// value (variable size)
// ```

type BNode []byte

// btype returns the type of the BNode
// The type should be one of BNODE_NODE or BNODE_LEAF
func (node BNode) btype() uint16 {
	return binary.LittleEndian.Uint16(node[0:2])
}

// nkeys returns the number of keys in the BNode
func (node BNode) nkeys() uint16 {
	return binary.LittleEndian.Uint16(node[2:4])
}

// setHeaders sets the node type and number of keys in the BNode header
func (node BNode) setHeaders(btype, nkeys uint16) {
	binary.LittleEndian.PutUint16(node[0:2], btype)
	binary.LittleEndian.PutUint16(node[2:4], nkeys)
}

// getPtr returns the pointer for the child at index idx
func (node BNode) getPtr(idx uint16) uint64 {
	if idx > node.nkeys() {
		panic("index out of bounds")
	}

	start := HEADER_SIZE + 8*idx
	return binary.LittleEndian.Uint64(node[start:])
}

// setPtr sets the pointer for the child at index idx
func (node BNode) setPtr(idx uint16, ptr uint64) {
	if idx > node.nkeys() {
		panic("index out of bounds")
	}

	start := HEADER_SIZE + 8*idx
	binary.LittleEndian.PutUint64(node[start:], ptr)
}
