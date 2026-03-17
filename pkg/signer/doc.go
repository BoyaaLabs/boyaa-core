// Package signer provides ECDSA signing and recovery for Boyaa chain transactions.
//
// Basic usage:
//
//	s, _ := signer.NewSigner("0x...")
//	address := s.Address()
//	sig, _ := s.Sign(hash)
package signer
