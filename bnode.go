package main

import "encoding/binary"

const (
	BNODE_NODE = 1 // internal node
	BNODE_LEAF = 2 // leaf node

	HEADER_SIZE              = 4 // header size in bytes (type + nkeys)
	TYPE_SIZE                = 2 // size of type field in bytes
	NKEYS_SIZE               = 2 // size of nkeys field in bytes
	CHILD_POINTER_SIZE       = 8 // size of pointer field in bytes
	KV_OFFSET_SIZE           = 2 // size of offset field in bytes
	KV_HEADER_SIZE           = 4 // size of key-value header (key length + value length)
	KV_HEADER_KEY_LEN_SIZE   = 2 // size of key length field in bytes
	KV_HEADER_VALUE_LEN_SIZE = 2 // size of value length field in bytes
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
	if idx >= node.nkeys() {
		panic("index out of bounds")
	}

	start := HEADER_SIZE + CHILD_POINTER_SIZE*idx
	return binary.LittleEndian.Uint64(node[start:])
}

// setPtr sets the pointer for the child at index idx
func (node BNode) setPtr(idx uint16, ptr uint64) {
	if idx >= node.nkeys() {
		panic("index out of bounds")
	}

	start := HEADER_SIZE + CHILD_POINTER_SIZE*idx
	binary.LittleEndian.PutUint64(node[start:], ptr)
}

// offsetPos returns the position of the offset for the key-value pair at idx
// (1-based index)
func (node BNode) offsetPos(idx uint16) uint16 {
	if idx >= node.nkeys() {
		panic("index out of bounds")
	}
	if idx == 0 {
		return 0
	}
	return HEADER_SIZE + CHILD_POINTER_SIZE*node.nkeys() + KV_OFFSET_SIZE*idx
}

// getOffset returns the offset value for the key-value pair at idx
func (node BNode) getOffset(idx uint16) uint16 {
	kvPos := node.offsetPos(idx)
	return binary.LittleEndian.Uint16(node[kvPos:])
}

// setOffset sets the offset value for the key-value pair at idx
func (node BNode) setOffset(idx uint16, offset uint16) {
	kvOffsetPos := node.offsetPos(idx)
	binary.LittleEndian.PutUint16(node[kvOffsetPos:], offset)
}

// kvPos returns the absolute position of the key-value pair at idx
func (node BNode) kvPos(idx uint16) uint16 {
	if idx >= node.nkeys() {
		panic("index out of bounds")
	}
	return HEADER_SIZE + CHILD_POINTER_SIZE*node.nkeys() + KV_OFFSET_SIZE*node.nkeys() + node.getOffset(idx)
}

// getKey returns the key for the key-value pair at idx
func (node BNode) getKey(idx uint16) []byte {
	if idx >= node.nkeys() {
		panic("index out of bounds")
	}
	kvPos := node.kvPos(idx)
	keyLen := binary.LittleEndian.Uint16(node[kvPos : kvPos+KV_HEADER_KEY_LEN_SIZE])
	return node[kvPos+KV_HEADER_SIZE : kvPos+KV_HEADER_SIZE+keyLen]
}

// getValue returns the value for the key-value pair at idx
func (node BNode) getValue(idx uint16) []byte {
	if idx >= node.nkeys() {
		panic("index out of bounds")
	}
	kvPos := node.kvPos(idx)
	keyLen := binary.LittleEndian.Uint16(node[kvPos : kvPos+KV_HEADER_KEY_LEN_SIZE])
	valueLen := binary.LittleEndian.Uint16(node[kvPos+KV_HEADER_KEY_LEN_SIZE : kvPos+KV_HEADER_SIZE])
	return node[kvPos+KV_HEADER_SIZE+keyLen : kvPos+KV_HEADER_SIZE+keyLen+valueLen]
}

// nBytes returns the total number of bytes used by the BNode
func (node BNode) nBytes() uint16 {
	return node.kvPos(node.nkeys())
}
