//go:build goexperiment.simd

package blur

import "simd/archsimd"

// NEON is part of every arm64 CPU.
func init() { convRow = convRowNEON }

// convRowNEON is convRow four outputs a vector: 16 a step in four
// accumulators, then 4 a step, then the scalar loop for the rest.
func convRowNEON(buf, k, out []float32, n, stride int) {
	i := 0
	for ; i+16 <= n; i += 16 {
		var a0, a1, a2, a3 archsimd.Float32x4
		for t, kv := range k {
			b := archsimd.BroadcastFloat32x4(kv)
			p := buf[i+t*stride : i+t*stride+16]
			a0 = archsimd.LoadFloat32x4(p[0:4]).MulAdd(b, a0)
			a1 = archsimd.LoadFloat32x4(p[4:8]).MulAdd(b, a1)
			a2 = archsimd.LoadFloat32x4(p[8:12]).MulAdd(b, a2)
			a3 = archsimd.LoadFloat32x4(p[12:16]).MulAdd(b, a3)
		}
		o := out[i : i+16]
		a0.Store(o[0:4])
		a1.Store(o[4:8])
		a2.Store(o[8:12])
		a3.Store(o[12:16])
	}
	for ; i+4 <= n; i += 4 {
		var a archsimd.Float32x4
		for t, kv := range k {
			a = archsimd.LoadFloat32x4(buf[i+t*stride:i+t*stride+4]).MulAdd(archsimd.BroadcastFloat32x4(kv), a)
		}
		a.Store(out[i : i+4])
	}
	convRowScalar(buf, k, out, i, n, stride)
}
