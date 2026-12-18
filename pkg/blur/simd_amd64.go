//go:build goexperiment.simd

package blur

import "simd/archsimd"

// Binaries for goamd64 v1 and v2 run on CPUs without AVX2 or FMA: they keep
// the scalar loop.
func init() {
	if archsimd.X86.AVX2() && archsimd.X86.FMA() {
		convRow = convRowAVX2
	}
}

// convRowAVX2 is convRow eight outputs a vector: 32 a step in four
// accumulators, then 8 a step, then the scalar loop for the rest. Every load
// ends at most at buf[n-1+(len(k)-1)×stride], as the scalar loop's.
func convRowAVX2(buf, k, out []float32, n, stride int) {
	i := 0
	for ; i+64 <= n; i += 64 {
		var a0, a1, a2, a3, a4, a5, a6, a7 archsimd.Float32x8
		for t, kv := range k {
			b := archsimd.BroadcastFloat32x8(kv)
			p := buf[i+t*stride : i+t*stride+64]
			a0 = archsimd.LoadFloat32x8(p[0:8]).MulAdd(b, a0)
			a1 = archsimd.LoadFloat32x8(p[8:16]).MulAdd(b, a1)
			a2 = archsimd.LoadFloat32x8(p[16:24]).MulAdd(b, a2)
			a3 = archsimd.LoadFloat32x8(p[24:32]).MulAdd(b, a3)
			a4 = archsimd.LoadFloat32x8(p[32:40]).MulAdd(b, a4)
			a5 = archsimd.LoadFloat32x8(p[40:48]).MulAdd(b, a5)
			a6 = archsimd.LoadFloat32x8(p[48:56]).MulAdd(b, a6)
			a7 = archsimd.LoadFloat32x8(p[56:64]).MulAdd(b, a7)
		}
		o := out[i : i+64]
		a0.Store(o[0:8])
		a1.Store(o[8:16])
		a2.Store(o[16:24])
		a3.Store(o[24:32])
		a4.Store(o[32:40])
		a5.Store(o[40:48])
		a6.Store(o[48:56])
		a7.Store(o[56:64])
	}
	for ; i+32 <= n; i += 32 {
		var a0, a1, a2, a3 archsimd.Float32x8
		for t, kv := range k {
			b := archsimd.BroadcastFloat32x8(kv)
			p := buf[i+t*stride : i+t*stride+32]
			a0 = archsimd.LoadFloat32x8(p[0:8]).MulAdd(b, a0)
			a1 = archsimd.LoadFloat32x8(p[8:16]).MulAdd(b, a1)
			a2 = archsimd.LoadFloat32x8(p[16:24]).MulAdd(b, a2)
			a3 = archsimd.LoadFloat32x8(p[24:32]).MulAdd(b, a3)
		}
		o := out[i : i+32]
		a0.Store(o[0:8])
		a1.Store(o[8:16])
		a2.Store(o[16:24])
		a3.Store(o[24:32])
	}
	for ; i+8 <= n; i += 8 {
		var a archsimd.Float32x8
		for t, kv := range k {
			a = archsimd.LoadFloat32x8(buf[i+t*stride:i+t*stride+8]).MulAdd(archsimd.BroadcastFloat32x8(kv), a)
		}
		a.Store(out[i : i+8])
	}
	convRowScalar(buf, k, out, i, n, stride)
}
