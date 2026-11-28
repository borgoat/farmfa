package main

/*
#include <stdint.h> // for uintptr_t
#include <stdlib.h>
#include <string.h>

typedef uintptr_t fm_dealer_t;

typedef struct fm_encrypted_toc {
	char *recipient;
	char *encrypted_toc;
} fm_encrypted_toc;

typedef struct fm_encrypted_tocs {
	fm_encrypted_toc *items;
	size_t length;
} fm_encrypted_tocs;
*/
import "C"

import (
	"errors"
	"runtime/cgo"
	"unsafe"

	"filippo.io/age"
	"github.com/borgoat/farmfa/deal"
)

type dealerCtx struct {
	players   []*deal.Player
	secret    string
	note      string
	threshold int
	err       error
}

func dealerContextFromHandle(handle C.fm_dealer_t) *dealerCtx {
	return cgo.Handle(handle).Value().(*dealerCtx)
}

//export fm_dealer_init
func fm_dealer_init(handle *C.fm_dealer_t) ReturnCode {
	// Same default threshold as the CLI
	*handle = C.fm_dealer_t(cgo.NewHandle(&dealerCtx{threshold: 3}))
	return OK
}

//export fm_dealer_free
func fm_dealer_free(handle C.fm_dealer_t) {
	cgo.Handle(handle).Delete()
}

//export fm_dealer_add_player
func fm_dealer_add_player(handle C.fm_dealer_t, recipient, key *C.char) ReturnCode {
	ctx := dealerContextFromHandle(handle)
	r := C.GoString(recipient)
	k := C.GoString(key)

	ageRecipient, err := age.ParseX25519Recipient(k)
	if err != nil {
		ctx.err = errors.Join(ctx.err, err)
		return ENOTARECIPIENT
	}
	player, err := deal.NewPlayer(r, deal.EncryptWithAge(ageRecipient))
	if err != nil {
		ctx.err = errors.Join(ctx.err, err)
		return EINVALIDPLAYER
	}

	ctx.players = append(ctx.players, player)

	return OK
}

//export fm_dealer_set_secret
func fm_dealer_set_secret(handle C.fm_dealer_t, secret *C.char) ReturnCode {
	ctx := dealerContextFromHandle(handle)
	s := C.GoString(secret)

	ctx.secret = s

	return OK
}

//export fm_dealer_set_note
func fm_dealer_set_note(handle C.fm_dealer_t, note *C.char) ReturnCode {
	ctx := dealerContextFromHandle(handle)
	n := C.GoString(note)

	ctx.note = n

	return OK
}

//export fm_dealer_set_threshold
func fm_dealer_set_threshold(handle C.fm_dealer_t, threshold C.int) ReturnCode {
	ctx := dealerContextFromHandle(handle)

	ctx.threshold = int(threshold)

	return OK
}

// fm_dealer_create_tocs fills encrypted_tocs, which the caller frees with fm_encrypted_tocs_free.
//
//export fm_dealer_create_tocs
func fm_dealer_create_tocs(handle C.fm_dealer_t, encrypted_tocs *C.fm_encrypted_tocs) ReturnCode {
	ctx := dealerContextFromHandle(handle)

	tocs, err := deal.CreateTocs(ctx.note, ctx.secret, ctx.players, ctx.threshold)
	if err != nil {
		ctx.err = errors.Join(ctx.err, err)
		return EFAILEDTOCS
	}

	encrypted_tocs.length = C.size_t(len(tocs))
	encrypted_tocs.items = (*C.fm_encrypted_toc)(C.calloc(C.size_t(len(tocs)), C.size_t(unsafe.Sizeof(C.fm_encrypted_toc{}))))

	items := unsafe.Slice(encrypted_tocs.items, len(tocs))
	i := 0
	for r, t := range tocs {
		items[i] = C.fm_encrypted_toc{
			recipient:     C.CString(r),
			encrypted_toc: C.CString(t),
		}
		i++
	}

	return OK
}

//export fm_encrypted_tocs_free
func fm_encrypted_tocs_free(encrypted_tocs *C.fm_encrypted_tocs) {
	for _, item := range unsafe.Slice(encrypted_tocs.items, encrypted_tocs.length) {
		C.free(unsafe.Pointer(item.recipient))
		C.free(unsafe.Pointer(item.encrypted_toc))
	}
	C.free(unsafe.Pointer(encrypted_tocs.items))
	encrypted_tocs.items = nil
	encrypted_tocs.length = 0
}

// fm_dealer_get_errors sets out to the errors so far, to free with fm_string_free, or to NULL if there are none.
//
//export fm_dealer_get_errors
func fm_dealer_get_errors(handle C.fm_dealer_t, out **C.char) {
	ctx := dealerContextFromHandle(handle)

	if ctx.err == nil {
		*out = nil
		return
	}
	*out = C.CString(ctx.err.Error())
}
