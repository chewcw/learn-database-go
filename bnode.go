package main

import "encoding/binary"

const (
	BNODE_NODE = 1 // internal node
	BNODE_LEAF = 2 // leaf node

	HEADER_SIZE              = 4 // header size in bytes (type + nkeys)
	HEADER_TYPE_SIZE         = 2 // size of type field in bytes
	HEADER_NKEYS_SIZE        = 2 // size of nkeys field in bytes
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
// Thus, the overall layout of a BNode is:
// | -- Type --  | -- NKeys --  | -- Pointers --  | -- EndOffsets -- | -- Key-Value Pairs -- |
// | 2 bytes     | 2 bytes      | nkeys * 8 bytes | nkeys * 2 bytes  |    variable size      |
// EndOffset0 is the end offset of the first key-value pair, i.e., the total
// size of the first key-value pair. EndOffset1 is the end offset of the second key-value pair.

type BNode []byte

// btype returns the type of the BNode
// The type should be one of BNODE_NODE or BNODE_LEAF
func (node BNode) btype() uint16 {
	return binary.LittleEndian.Uint16(node[:HEADER_TYPE_SIZE])
}

// nkeys returns the number of keys in the BNode
func (node BNode) nkeys() uint16 {
	return binary.LittleEndian.Uint16(node[HEADER_TYPE_SIZE : HEADER_TYPE_SIZE+HEADER_NKEYS_SIZE])
}

// setHeader sets the node type and number of keys in the BNode header
func (node BNode) setHeader(btype, nkeys uint16) {
	binary.LittleEndian.PutUint16(node[:HEADER_TYPE_SIZE], btype)
	binary.LittleEndian.PutUint16(node[HEADER_TYPE_SIZE:HEADER_TYPE_SIZE+HEADER_NKEYS_SIZE], nkeys)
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

// endOffsetPos returns the end offset for the key-value pair at idx
// The layout is as follows:
// | Header | Ptrs | Offset0 | Offset1 | KV0   |  KV1    |
// | ****** | **** |************************** offset0   offset1
// | ****** | **** |******************* idx0   idx1      idx2
func (node BNode) endOffsetPos(idx uint16) uint16 {
	if idx >= node.nkeys() || idx <= 0 {
		panic("index out of bounds")
	}
	return HEADER_SIZE + CHILD_POINTER_SIZE*node.nkeys() + KV_OFFSET_SIZE*(idx-1)
}

// getEndOffset returns the end offset value for the key-value pair at idx
func (node BNode) getEndOffset(idx uint16) uint16 {
	if idx == 0 {
		return 0
	}
	kvPos := node.endOffsetPos(idx)
	return binary.LittleEndian.Uint16(node[kvPos:])
}

// setEndOffset sets the end offset value for the key-value pair at idx
func (node BNode) setEndOffset(idx uint16, offset uint16) {
	if idx > 0 {
		kvOffsetPos := node.endOffsetPos(idx)
		binary.LittleEndian.PutUint16(node[kvOffsetPos:], offset)
	}
}

// kvPos returns the absolute position of the key-value pair at idx
func (node BNode) kvPos(idx uint16) uint16 {
	if idx >= node.nkeys() {
		panic("index out of bounds")
	}
	return HEADER_SIZE + CHILD_POINTER_SIZE*node.nkeys() + KV_OFFSET_SIZE*node.nkeys() + node.getEndOffset(idx)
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
