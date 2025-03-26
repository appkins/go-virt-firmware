package varstore

import (
	"encoding/binary"
	"io/ioutil"
	"log"
	"sort"

	"github.com/appkins/go-virt-firmware/pkg/efi/efivar"
	"github.com/appkins/go-virt-firmware/pkg/efi/guids"
	"github.com/appkins/go-virt-firmware/pkg/efi/ucs16"
)

type Edk2VarStore struct {
	filename string
	filedata []byte
	start    int
	end      int
}

func NewEdk2VarStore(filename string) *Edk2VarStore {
	vs := &Edk2VarStore{filename: filename}
	vs.readFile()
	vs.parseVolume()
	return vs
}

func (vs *Edk2VarStore) findNvData(data []byte) int {
	offset := 0
	for offset+64 < len(data) {
		guid := guids.ParseBin(data[offset+16:])
		if guid.String() == guids.NvData {
			return offset
		}
		if guid.String() == guids.Ffs {
			tlen := binary.LittleEndian.Uint64(data[offset+32 : offset+40])
			offset += int(tlen)
			continue
		}
		offset += 1024
	}
	return -1
}

func (vs *Edk2VarStore) readFile() {
	log.Printf("reading raw edk2 varstore from %s", vs.filename)
	data, err := ioutil.ReadFile(vs.filename)
	if err != nil {
		log.Fatalf("failed to read file: %v", err)
	}
	vs.filedata = data
}

func (vs *Edk2VarStore) parseVolume() {
	offset := vs.findNvData(vs.filedata)
	if offset == -1 {
		log.Fatalf("%s: varstore not found", vs.filename)
	}
	guid := guids.ParseBin(vs.filedata[offset+16:])
	vlen := binary.LittleEndian.Uint64(vs.filedata[offset+32 : offset+40])
	sig := binary.LittleEndian.Uint64(vs.filedata[offset+40 : offset+48])
	attr := binary.LittleEndian.Uint32(vs.filedata[offset+48 : offset+52])
	hlen := binary.LittleEndian.Uint16(vs.filedata[offset+52 : offset+54])
	csum := binary.LittleEndian.Uint16(vs.filedata[offset+54 : offset+56])
	xoff := binary.LittleEndian.Uint32(vs.filedata[offset+56 : offset+60])
	rev := binary.LittleEndian.Uint32(vs.filedata[offset+60 : offset+64])
	blocks := binary.LittleEndian.Uint32(vs.filedata[offset+64 : offset+68])
	blksize := binary.LittleEndian.Uint32(vs.filedata[offset+68 : offset+72])

	log.Printf("vol=%s vlen=0x%x rev=%d blocks=%d*%d (0x%x)",
		guids.Name(guid), vlen, rev, blocks, blksize, blocks*blksize)

	if sig != 0x4856465f {
		log.Fatalf("%s: not a firmware volume", vs.filename)
	}
	if guid.String() != guids.NvData {
		log.Fatalf("%s: not a variable store", vs.filename)
	}
	vs.parseVarstore(offset + int(hlen))
}

func (vs *Edk2VarStore) parseVarstore(start int) {
	guid := guids.ParseBin(vs.filedata[start:])
	size := binary.LittleEndian.Uint32(vs.filedata[start+16 : start+20])
	storefmt := vs.filedata[start+20]
	state := vs.filedata[start+21]

	log.Printf("varstore=%s size=0x%x format=0x%x state=0x%x",
		guids.Name(guid), size, storefmt, state)

	if guid.String() != guids.AuthVars {
		log.Fatalf("%s: unknown varstore guid", vs.filename)
	}
	if storefmt != 0x5a {
		log.Fatalf("%s: unknown varstore format", vs.filename)
	}
	if state != 0xfe {
		log.Fatalf("%s: unknown varstore state", vs.filename)
	}

	vs.start = start + 16 + 12
	vs.end = start + int(size)
	log.Printf("var store range: 0x%x -> 0x%x", vs.start, vs.end)
}

func (vs *Edk2VarStore) getVarList() efivar.EfiVarList {
	pos := vs.start
	varlist := efivar.EfiVarList{}
	for pos < vs.end {
		magic := binary.LittleEndian.Uint16(vs.filedata[pos:])
		if magic != 0x55aa {
			break
		}
		state := vs.filedata[pos+2]
		attr := binary.LittleEndian.Uint32(vs.filedata[pos+4:])
		count := binary.LittleEndian.Uint64(vs.filedata[pos+8:])

		pk := binary.LittleEndian.Uint32(vs.filedata[pos+32:])
		nsize := binary.LittleEndian.Uint32(vs.filedata[pos+36:])
		dsize := binary.LittleEndian.Uint32(vs.filedata[pos+40:])

		if state == 0x3f {
			varName := ucs16.FromUcs16(vs.filedata[pos+44+16:])
			varData := vs.filedata[pos+44+16+nsize : pos+44+16+nsize+dsize]
			varItem := efivar.EfiVar{
				Name:  varName,
				Guid:  guids.ParseBin(vs.filedata[pos+44:]),
				Attr:  attr,
				Data:  varData,
				Count: count,
				Pkidx: pk,
			}
			varItem.ParseTime(vs.filedata[pos+16:])
			varlist[string(varItem.Name)] = varItem
		}

		pos += 44 + 16 + int(nsize) + int(dsize)
		pos = (pos + 3) & ^3 // align
	}
	return varlist
}

func (vs *Edk2VarStore) bytesVar(varItem efivar.EfiVar) []byte {
	blob := make([]byte, 0)
	blob = append(blob, make([]byte, 0, 44)...)
	binary.LittleEndian.PutUint16(blob[0:], 0x55aa)
	blob[2] = 0x3f
	binary.LittleEndian.PutUint32(blob[4:], varItem.Attr)
	binary.LittleEndian.PutUint64(blob[8:], varItem.Count)
	blob = append(blob, varItem.BytesTime()...)
	binary.LittleEndian.PutUint32(blob[16:], varItem.Pkidx)
	binary.LittleEndian.PutUint32(blob[20:], uint32(len(varItem.Name)))
	binary.LittleEndian.PutUint32(blob[24:], uint32(len(varItem.Data)))
	blob = append(blob, varItem.Guid.BytesLE...)
	blob = append(blob, varItem.Name...)
	blob = append(blob, varItem.Data...)
	for len(blob)%4 != 0 {
		blob = append(blob, 0xff)
	}
	return blob
}

func (vs *Edk2VarStore) bytesVarList(varlist efivar.EfiVarList) []byte {
	blob := []byte{}
	keys := make([]string, 0, len(varlist))
	for k := range varlist {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		blob = append(blob, vs.bytesVar(varlist[key])...)
	}
	if len(blob) > vs.end-vs.start {
		log.Fatalf("varstore is too small")
	}
	return blob
}

func (vs *Edk2VarStore) bytesVarStore(varlist efivar.EfiVarList) []byte {
	blob := append([]byte{}, vs.filedata[:vs.start]...)
	blob = append(blob, vs.bytesVarList(varlist)...)
	for len(blob) < vs.end {
		blob = append(blob, 0xff)
	}
	blob = append(blob, vs.filedata[vs.end:]...)
	return blob
}

func (vs *Edk2VarStore) writeVarStore(filename string, varlist efivar.EfiVarList) {
	log.Printf("writing raw edk2 varstore to %s", filename)
	blob := vs.bytesVarStore(varlist)
	if err := ioutil.WriteFile(filename, blob, 0644); err != nil {
		log.Fatalf("failed to write file: %v", err)
	}
}
