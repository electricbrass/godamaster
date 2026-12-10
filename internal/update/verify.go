// Copyright (C) 2026 Mia McMahill
//
// This program is free software; you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation; either version 2 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.

package update

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
)

func verifySignature(message, signature []byte) error {
	block, _ := pem.Decode([]byte(publicKey))
	if block == nil {
		return errors.New("invalid public key PEM")
	}

	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("parse public key: %w", err)
	}

	key, ok := parsed.(ed25519.PublicKey)
	if !ok {
		return errors.New("public key is not Ed25519")
	}

	if len(signature) != ed25519.SignatureSize {
		return fmt.Errorf(
			"invalid signature size: expected %d bytes, got %d",
			ed25519.SignatureSize,
			len(signature),
		)
	}

	if !ed25519.Verify(key, message, signature) {
		return errors.New("manifest signature verification failed")
	}

	return nil
}
