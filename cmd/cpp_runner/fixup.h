#ifndef FIXUP_H
#define FIXUP_H

typedef unsigned long long size_t;
typedef long long intptr_t;

// Minimal FILE struct to avoid stdio.h
struct _IO_FILE;
typedef struct _IO_FILE FILE;

#define NULL 0

extern "C" {
    int printf(const char*, ...);
    int fprintf(FILE*, const char*, ...);
    FILE* fopen(const char*, const char*);
    int fclose(FILE*);
    char* fgets(char*, int, FILE*);
    int sscanf(const char*, const char*, ...);
    char* strcpy(char*, const char*);
    char* strcat(char*, const char*);
    char* strtok(char*, const char*);
    double atof(const char*);
    int atoi(const char*);

    double exp(double);
    double log(double);
    double log10(double);
    double sqrt(double);
    double pow(double, double);
    double sin(double);
    double cos(double);
    double fabs(double);
    double atan2(double, double);
    
    // For ITM source specifically
    #define __int32 int
    #define assert(x) ((void)0)
}

// Map these because itm_source uses them without namespace but expects them to be standard
#define abs fabs

namespace std {
    template<typename T> struct complex {
        T _r, _i;
        complex(T r=0, T i=0) : _r(r), _i(i) {}
        T real() const { return _r; }
        T imag() const { return _i; }
    };

    template<typename T> T abs(const complex<T>& c) {
        return ::sqrt(c._r*c._r + c._i*c._i);
    }
    
    template<typename T> complex<T> sqrt(const complex<T>& c) {
        double r = abs(c);
        double re = c.real();
        double diff = r - re;
        if (diff < 0) diff = -diff;
        return complex<T>(::sqrt((r+re)/2.0), (c.imag() >= 0 ? 1 : -1) * ::sqrt(diff/2.0));
    }

    template<typename T> complex<T> operator/(const complex<T>& a, const complex<T>& b) {
        double d = b.real()*b.real() + b.imag()*b.imag();
        return complex<T>((a.real()*b.real() + a.imag()*b.imag())/d, (a.imag()*b.real() - a.real()*b.imag())/d);
    }
    template<typename T> complex<T> operator/(const complex<T>& a, T b) {
        return complex<T>(a.real() / b, a.imag() / b);
    }
    template<typename T> complex<T> operator/(T a, const complex<T>& b) {
        return complex<T>(a, 0) / b;
    }
    template<typename T> complex<T> operator-(T a, const complex<T>& b) {
        return complex<T>(a - b.real(), -b.imag());
    }
    template<typename T> complex<T> operator-(const complex<T>& a, T b) {
        return complex<T>(a.real() - b, a.imag());
    }
    template<typename T> complex<T> operator+(const complex<T>& a, const complex<T>& b) {
        return complex<T>(a.real() + b.real(), a.imag() + b.imag());
    }
    template<typename T> complex<T> operator+(T a, const complex<T>& b) {
        return complex<T>(a + b.real(), b.imag());
    }
    template<typename T> complex<T> operator+(const complex<T>& a, T b) {
        return complex<T>(a.real() + b, a.imag());
    }
    template<typename T> complex<T> operator-(const complex<T>& a, const complex<T>& b) {
        return complex<T>(a.real() - b.real(), a.imag() - b.imag());
    }
    template<typename T> complex<T> operator*(const complex<T>& a, const complex<T>& b) {
        return complex<T>(a.real()*b.real() - a.imag()*b.imag(), a.real()*b.imag() + a.imag()*b.real());
    }
    template<typename T> complex<T> operator*(const complex<T>& a, T b) {
        return complex<T>(a.real() * b, a.imag() * b);
    }
    template<typename T> complex<T> operator*(T a, const complex<T>& b) {
        return complex<T>(a * b.real(), a * b.imag());
    }
}

#endif
