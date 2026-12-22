//go:build windows && !gdiplus_sim

package main

func simBegin(*canvas) {}
func simShape(*canvas) {}
func simEnd(*canvas)   {}

func simClip(_ *canvas, b [4]int32) [4]int32 { return b }
