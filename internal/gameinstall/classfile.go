package gameinstall

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// classConstants reads the ConstantValue attributes of Java String fields.
func classConstants(data []byte) (map[string]string, error) {
	r := classReader{data: data}
	header := r.take(8)
	if len(header) != 8 || binary.BigEndian.Uint32(header[:4]) != 0xcafebabe {
		return nil, errors.New("invalid Java class")
	}
	pool := make([]classConstant, r.u2())
	for index := 1; index < len(pool); index++ {
		tag := r.take(1)
		if len(tag) == 0 {
			return nil, r.err
		}
		switch tag[0] {
		case 1:
			size := int(r.u2())
			pool[index].utf = string(r.take(size))
		case 8:
			pool[index].ref = r.u2()
		case 3, 4, 9, 10, 11, 12, 17, 18:
			r.take(4)
		case 5, 6:
			r.take(8)
			index++
		case 7, 16, 19, 20:
			r.take(2)
		case 15:
			r.take(3)
		default:
			return nil, fmt.Errorf("unsupported Java constant type %d", tag[0])
		}
	}
	r.take(6)
	interfaces := r.u2()
	r.take(2 * int(interfaces))
	result := make(map[string]string)
	fields := r.u2()
	for range fields {
		r.take(2)
		name := lookupClassConstant(pool, r.u2()).utf
		descriptor := lookupClassConstant(pool, r.u2()).utf
		attributes := r.u2()
		for range attributes {
			attr := lookupClassConstant(pool, r.u2()).utf
			if attrSize := r.take(4); len(attrSize) == 4 {
				size := int(binary.BigEndian.Uint32(attrSize))
				if attr == "ConstantValue" && descriptor == "Ljava/lang/String;" && size == 2 {
					ref := lookupClassConstant(pool, r.u2()).ref
					result[name] = lookupClassConstant(pool, ref).utf
				} else {
					r.take(size)
				}
			} else {
				return nil, r.err
			}
		}
	}
	return result, r.err
}

type classConstant struct {
	utf string
	ref uint16
}

func lookupClassConstant(pool []classConstant, index uint16) classConstant {
	if int(index) >= len(pool) {
		return classConstant{}
	}
	return pool[index]
}

type classReader struct {
	data []byte
	err  error
}

func (r *classReader) take(count int) []byte {
	if r.err != nil {
		return nil
	}
	if count < 0 || count > len(r.data) {
		r.err = io.ErrUnexpectedEOF
		return nil
	}
	value := r.data[:count]
	r.data = r.data[count:]
	return value
}

func (r *classReader) u2() uint16 {
	if value := r.take(2); len(value) == 2 {
		return binary.BigEndian.Uint16(value)
	}
	return 0
}
