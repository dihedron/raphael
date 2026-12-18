// Same restructured algorithm as fast.Gaussian, in C: scalar vs explicit AVX2/FMA.
#include <immintrin.h>
#include <math.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

static int kernel(double r, int trunc, float *out) {
    int n = (int)ceil(2 * r + 1);
    double *k = malloc(n * sizeof *k);
    double x = -r;
    for (int i = 0; i < n; i++, x += 1) k[i] = exp(-(x * x / 4 / r));
    int lo = 0, hi = n;
    if (trunc) {
        int c = n / 2, half = (int)ceil(4 * sqrt(2 * r));
        if (half < c) { lo = c - half; hi = c + half + 1; }
    }
    double s = 0;
    for (int i = lo; i < hi; i++) s += k[i];
    for (int i = lo; i < hi; i++) out[i - lo] = (float)(k[i] / s);
    free(k);
    return hi - lo;
}

static inline uint8_t c8(float v) { return v <= 0 ? 0 : v >= 255 ? 255 : (uint8_t)v; }

static void pass(const uint8_t *src, int w, int h, const float *k, int L, uint8_t *dst, int simd) {
    int R = L / 2;
#pragma omp parallel
    {
        float *buf = aligned_alloc(32, ((size_t)(w + L + 8) * 4 * sizeof(float) + 31) / 32 * 32);
#pragma omp for schedule(static)
        for (int y = 0; y < h; y++) {
            const uint8_t *row = src + (size_t)y * w * 4;
            for (int i = 0; i < w + L + 7; i++) {
                int sx = i - R; sx = sx < 0 ? 0 : sx >= w ? w - 1 : sx;
                for (int c = 0; c < 4; c++) buf[i * 4 + c] = row[sx * 4 + c];
            }
            int x = 0;
            if (simd) {
                // 8 output pixels per iteration: 4 ymm accumulators, each = 2 RGBA pixels
                for (; x + 8 <= w; x += 8) {
                    __m256 a0 = _mm256_setzero_ps(), a1 = a0, a2 = a0, a3 = a0;
                    const float *p = buf + x * 4;
                    for (int t = 0; t < L; t++) {
                        __m256 kv = _mm256_broadcast_ss(k + t);
                        const float *q = p + t * 4;
                        a0 = _mm256_fmadd_ps(_mm256_loadu_ps(q + 0), kv, a0);
                        a1 = _mm256_fmadd_ps(_mm256_loadu_ps(q + 8), kv, a1);
                        a2 = _mm256_fmadd_ps(_mm256_loadu_ps(q + 16), kv, a2);
                        a3 = _mm256_fmadd_ps(_mm256_loadu_ps(q + 24), kv, a3);
                    }
                    float o[32];
                    _mm256_storeu_ps(o, a0); _mm256_storeu_ps(o + 8, a1);
                    _mm256_storeu_ps(o + 16, a2); _mm256_storeu_ps(o + 24, a3);
                    for (int j = 0; j < 8; j++) {
                        uint8_t *d = dst + ((size_t)(x + j) * h + y) * 4;
                        for (int c = 0; c < 4; c++) d[c] = c8(o[j * 4 + c]);
                    }
                }
            }
            for (; x < w; x++) {
                float r = 0, g = 0, b = 0, a = 0;
                const float *p = buf + x * 4;
                for (int t = 0; t < L; t++) {
                    float kv = k[t];
                    r += p[t * 4] * kv; g += p[t * 4 + 1] * kv; b += p[t * 4 + 2] * kv; a += p[t * 4 + 3] * kv;
                }
                uint8_t *d = dst + ((size_t)x * h + y) * 4;
                d[0] = c8(r); d[1] = c8(g); d[2] = c8(b); d[3] = c8(a);
            }
        }
        free(buf);
    }
}

static double now(void) { struct timespec t; clock_gettime(CLOCK_MONOTONIC, &t); return t.tv_sec + t.tv_nsec * 1e-9; }

int main(int argc, char **argv) {
    int side = atoi(argv[1]); double r = atof(argv[2]); int simd = atoi(argv[3]);
    size_t n = (size_t)side * side * 4;
    uint8_t *in = malloc(n), *tmp = malloc(n), *out = malloc(n), *ref = malloc(n);
    char fn[256];
    snprintf(fn, sizeof fn, "/tmp/in_%d.raw", side);
    FILE *f = fopen(fn, "rb");
    if (!f || fread(in, 1, n, f) != n) { fprintf(stderr, "cannot read %s: run the Go benchmark first\n", fn); return 1; }
    fclose(f);
    snprintf(fn, sizeof fn, "/tmp/ref_%d_%g.raw", side, r);
    f = fopen(fn, "rb"); int haveref = f && fread(ref, 1, n, f) == n; if (f) fclose(f);
    float *k = malloc(((size_t)2 * r + 3) * sizeof *k);
    for (int trunc = 0; trunc <= 1; trunc++) {
        int L = kernel(r, trunc, k);
        double t0 = now();
        pass(in, side, side, k, L, tmp, simd);
        pass(tmp, side, side, k, L, out, simd);
        double t = now() - t0;
        int mx = 0; double sum = 0;
        if (haveref) for (size_t i = 0; i < n; i++) { int d = abs(out[i] - ref[i]); if (d > mx) mx = d; sum += d; }
        printf("C %-6s %-11s %9.3fs  maxdiff %3d  meandiff %.4f\n", simd ? "AVX2" : "scalar",
               trunc ? "4σ kernel" : "same kern", t, mx, sum / n);
    }
    return 0;
}
