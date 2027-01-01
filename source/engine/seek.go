package main

import (
	"fmt"
	"strings"

	"github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/msg"
	"google.golang.org/protobuf/proto"
)

// Native demos put independently decodable DEM_FullPacket records immediately
// after the regular packet at the same tick. A 5s interval gives the player
// nearby restore points rather than having to replay the entire recording.
const seekIntervalTicks = 5 * 64

type seekPathKey struct {
	n       uint8
	indices [8]int32
}

func seekKey(path []int) (seekPathKey, error) {
	var k seekPathKey
	if len(path) == 0 || len(path) > len(k.indices) {
		return k, fmt.Errorf("unsupported snapshot field path %v", path)
	}
	k.n = uint8(len(path))
	for i, v := range path {
		k.indices[i] = int32(v)
	}
	return k, nil
}
func (k seekPathKey) childOf(parent seekPathKey) bool {
	if k.n <= parent.n {
		return false
	}
	for i := uint8(0); i < parent.n; i++ {
		if k.indices[i] != parent.indices[i] {
			return false
		}
	}
	return true
}

type seekEntity struct {
	index, classID, serial int32
	spawnGroup             uint32
	fields                 map[seekPathKey]fieldUpdate
}

// Record exactly the network fields already sent, including full dynamic
// arrays, baseline overrides, body motion, score/clock and item identity.
// Removed entities/array elements must not reappear after a seek.
type seekState struct {
	entities map[int32]*seekEntity
}

func newSeekState() *seekState { return &seekState{entities: make(map[int32]*seekEntity)} }

func (s *seekState) apply(ops []entityOp) error {
	for _, op := range ops {
		if op.cmd == 3 {
			delete(s.entities, op.index)
			continue
		}
		e := s.entities[op.index]
		if op.cmd == 2 {
			e = &seekEntity{index: op.index, classID: op.classID, serial: op.serial, spawnGroup: op.spawnGroup, fields: make(map[seekPathKey]fieldUpdate)}
			s.entities[op.index] = e
		}
		if e == nil {
			return fmt.Errorf("seek state: update missing entity %d", op.index)
		}
		for _, u := range op.updates {
			k, err := seekKey(u.path)
			if err != nil {
				return err
			}
			// Parent CUtlVector values carry a length. The vector's indexed
			// children are separate fields; a shrink invalidates those children.
			// Fixed arrays/coordinate vectors do not have a length update.
			if strings.Contains(u.spec.varType, "UtlVector") || strings.Contains(u.spec.baseType, "UtlVector") {
				if length, ok := u.val.(uint32); ok {
					if previous, exists := e.fields[k]; exists && toUint64(previous.val) > uint64(length) {
						for child := range e.fields {
							if child.childOf(k) && uint64(child.indices[k.n]) >= uint64(length) {
								delete(e.fields, child)
							}
						}
					}
				}
			}
			if bytesValue, ok := u.val.([]byte); ok {
				u.val = append([]byte(nil), bytesValue...)
			}
			e.fields[k] = u
		}
	}
	return nil
}
func (s *seekState) fullOps() []entityOp {
	ops := make([]entityOp, 0, len(s.entities))
	for _, e := range s.entities {
		updates := make([]fieldUpdate, 0, len(e.fields))
		for _, u := range e.fields {
			updates = append(updates, u)
		}
		ops = append(ops, entityOp{index: e.index, cmd: 2, classID: e.classID, serial: e.serial, spawnGroup: e.spawnGroup, updates: updates})
	}
	return ops
}
func replayTickMessage(tick uint32) *msg.CNETMsg_Tick {
	return &msg.CNETMsg_Tick{
		Tick:                            proto.Uint32(tick),
		HostComputationtime:             proto.Uint32(1500),
		HostComputationtimeStdDeviation: proto.Uint32(100),
		HostUnfilteredFrametime:         proto.Uint32(15625),
	}
}
func (s *seekState) fullPacket(ds *donorSchema, tick uint32, spawnGroupSequence uint32, tables *msg.CDemoStringTables) (*msg.CDemoFullPacket, error) {
	pe, err := buildPacketEntities(ds, s.fullOps(), 4096, false, 0, int32(tick), spawnGroupSequence)
	if err != nil {
		return nil, err
	}
	var packet netPacketBuilder
	// Native keyframes contain tick and a full, non-delta entity snapshot.
	// Do not copy startup spawn messages, game events, kills, MVP or one-shot
	// sound effects from the live packet into a keyframe.
	if err = packet.addMsg(4, replayTickMessage(tick)); err != nil {
		return nil, err
	}
	if err = packet.addMsg(55, pe); err != nil {
		return nil, err
	}
	if tables == nil {
		tables = &msg.CDemoStringTables{}
	}
	return &msg.CDemoFullPacket{StringTable: tables, Packet: &msg.CDemoPacket{Data: packet.bytes()}}, nil
}
