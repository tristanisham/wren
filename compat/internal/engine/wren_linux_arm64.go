// Code generated for linux/arm64 by 'ccgo -o compat/internal/engine/wren_linux_arm64.go --package-name engine --prefix-external X -DWREN_COMPUTED_GOTO=0 -Dinline= -Isrc/include -Isrc/vm -Isrc/optional src/vm/wren_compiler.c src/vm/wren_core.c src/vm/wren_debug.c src/vm/wren_primitive.c src/vm/wren_utils.c src/vm/wren_value.c src/vm/wren_vm.c src/optional/wren_opt_meta.c src/optional/wren_opt_random.c', DO NOT EDIT.

//go:build linux && arm64

package engine

import (
	"reflect"
	"unsafe"

	"modernc.org/libc"
)

var _ reflect.Type
var _ unsafe.Pointer

const BUFSIZ = 1024
const E2BIG = 7
const EACCES = 13
const EADDRINUSE = 98
const EADDRNOTAVAIL = 99
const EADV = 68
const EAFNOSUPPORT = 97
const EAGAIN = 11
const EALREADY = 114
const EBADE = 52
const EBADF = 9
const EBADFD = 77
const EBADMSG = 74
const EBADR = 53
const EBADRQC = 56
const EBADSLT = 57
const EBFONT = 59
const EBUSY = 16
const ECANCELED = 125
const ECHILD = 10
const ECHRNG = 44
const ECOMM = 70
const ECONNABORTED = 103
const ECONNREFUSED = 111
const ECONNRESET = 104
const EDEADLK = 35
const EDEADLOCK = "EDEADLK"
const EDESTADDRREQ = 89
const EDOM = 33
const EDOTDOT = 73
const EDQUOT = 122
const EEXIST = 17
const EFAULT = 14
const EFBIG = 27
const EHOSTDOWN = 112
const EHOSTUNREACH = 113
const EHWPOISON = 133
const EIDRM = 43
const EILSEQ = 84
const EINPROGRESS = 115
const EINTR = 4
const EINVAL = 22
const EIO = 5
const EISCONN = 106
const EISDIR = 21
const EISNAM = 120
const EKEYEXPIRED = 127
const EKEYREJECTED = 129
const EKEYREVOKED = 128
const EL2HLT = 51
const EL2NSYNC = 45
const EL3HLT = 46
const EL3RST = 47
const ELIBACC = 79
const ELIBBAD = 80
const ELIBEXEC = 83
const ELIBMAX = 82
const ELIBSCN = 81
const ELNRNG = 48
const ELOOP = 40
const EMEDIUMTYPE = 124
const EMFILE = 24
const EMLINK = 31
const EMSGSIZE = 90
const EMULTIHOP = 72
const ENAMETOOLONG = 36
const ENAVAIL = 119
const ENETDOWN = 100
const ENETRESET = 102
const ENETUNREACH = 101
const ENFILE = 23
const ENOANO = 55
const ENOBUFS = 105
const ENOCSI = 50
const ENODATA = 61
const ENODEV = 19
const ENOENT = 2
const ENOEXEC = 8
const ENOKEY = 126
const ENOLCK = 37
const ENOLINK = 67
const ENOMEDIUM = 123
const ENOMEM = 12
const ENOMSG = 42
const ENONET = 64
const ENOPKG = 65
const ENOPROTOOPT = 92
const ENOSPC = 28
const ENOSR = 63
const ENOSTR = 60
const ENOSYS = 38
const ENOTBLK = 15
const ENOTCONN = 107
const ENOTDIR = 20
const ENOTEMPTY = 39
const ENOTNAM = 118
const ENOTRECOVERABLE = 131
const ENOTSOCK = 88
const ENOTSUP = "EOPNOTSUPP"
const ENOTTY = 25
const ENOTUNIQ = 76
const ENXIO = 6
const EOPNOTSUPP = 95
const EOVERFLOW = 75
const EOWNERDEAD = 130
const EPERM = 1
const EPFNOSUPPORT = 96
const EPIPE = 32
const EPROTO = 71
const EPROTONOSUPPORT = 93
const EPROTOTYPE = 91
const ERANGE = 34
const EREMCHG = 78
const EREMOTE = 66
const EREMOTEIO = 121
const ERESTART = 85
const ERFKILL = 132
const EROFS = 30
const ESHUTDOWN = 108
const ESOCKTNOSUPPORT = 94
const ESPIPE = 29
const ESRCH = 3
const ESRMNT = 69
const ESTALE = 116
const ESTRPIPE = 86
const ETIME = 62
const ETIMEDOUT = 110
const ETOOMANYREFS = 109
const ETXTBSY = 26
const EUCLEAN = 117
const EUNATCH = 49
const EUSERS = 87
const EWOULDBLOCK = "EAGAIN"
const EXDEV = 18
const EXFULL = 54
const EXIT_FAILURE = 1
const EXIT_SUCCESS = 0
const FILENAME_MAX = 4096
const FOPEN_MAX = 1000
const FP_ILOGB0 = "FP_ILOGBNAN"
const FP_INFINITE = 1
const FP_NAN = 0
const FP_NORMAL = 4
const FP_SUBNORMAL = 3
const FP_ZERO = 2
const HUGE = 3.40282346638528859812e+38
const HUGE_VALF = "INFINITY"
const INT16_MAX = 0x7fff
const INT32_MAX = 0x7fffffff
const INT64_MAX = 0x7fffffffffffffff
const INT8_MAX = 0x7f
const INTMAX_MAX = "INT64_MAX"
const INTMAX_MIN = "INT64_MIN"
const INTPTR_MAX = "INT64_MAX"
const INTPTR_MIN = "INT64_MIN"
const INT_FAST16_MAX = "INT32_MAX"
const INT_FAST16_MIN = "INT32_MIN"
const INT_FAST32_MAX = "INT32_MAX"
const INT_FAST32_MIN = "INT32_MIN"
const INT_FAST64_MAX = "INT64_MAX"
const INT_FAST64_MIN = "INT64_MIN"
const INT_FAST8_MAX = "INT8_MAX"
const INT_FAST8_MIN = "INT8_MIN"
const INT_LEAST16_MAX = "INT16_MAX"
const INT_LEAST16_MIN = "INT16_MIN"
const INT_LEAST32_MAX = "INT32_MAX"
const INT_LEAST32_MIN = "INT32_MIN"
const INT_LEAST64_MAX = "INT64_MAX"
const INT_LEAST64_MIN = "INT64_MIN"
const INT_LEAST8_MAX = "INT8_MAX"
const INT_LEAST8_MIN = "INT8_MIN"
const L_ctermid = 20
const L_cuserid = 20
const L_tmpnam = 20
const MASK_TAG = 7
const MATH_ERREXCEPT = 2
const MATH_ERRNO = 1
const MAX_FIELDS = 255
const MAX_INTERPOLATION_NESTING = 8
const MAX_LOCALS = 256
const MAX_METHODS = 65535
const MAX_METHOD_NAME = 64
const MAX_MODULE_VARS = 65536
const MAX_PARAMETERS = 16
const MAX_UPVALUES = 256
const MAX_VARIABLE_NAME = 64
const M_1_PI = 0.31830988618379067154
const M_2_PI = 0.63661977236758134308
const M_2_SQRTPI = 1.12837916709551257390
const M_E = 2.7182818284590452354
const M_LN10 = 2.30258509299404568402
const M_LN2 = 0.69314718055994530942
const M_LOG10E = 0.43429448190325182765
const M_LOG2E = 1.4426950408889634074
const M_PI = 3.14159265358979323846
const M_PI_2 = 1.57079632679489661923
const M_PI_4 = 0.78539816339744830962
const M_SQRT1_2 = 0.70710678118654752440
const M_SQRT2 = 1.41421356237309504880
const PTRDIFF_MAX = "INT64_MAX"
const PTRDIFF_MIN = "INT64_MIN"
const P_tmpdir = "/tmp"
const RAND_MAX = 0x7fffffff
const SIG_ATOMIC_MAX = "INT32_MAX"
const SIG_ATOMIC_MIN = "INT32_MIN"
const SIZE_MAX = "UINT64_MAX"
const TAG_FALSE = 2
const TAG_NAN = 0
const TAG_NULL = 1
const TAG_TRUE = 3
const TAG_UNDEFINED = 4
const TAG_UNUSED2 = 5
const TAG_UNUSED3 = 6
const TAG_UNUSED4 = 7
const TMP_MAX = 10000
const UINT16_MAX = 0xffff
const UINT32_MAX = "0xffffffffu"
const UINT64_MAX = "0xffffffffffffffffu"
const UINT8_MAX = 0xff
const UINTMAX_MAX = "UINT64_MAX"
const UINTPTR_MAX = "UINT64_MAX"
const UINT_FAST16_MAX = "UINT32_MAX"
const UINT_FAST32_MAX = "UINT32_MAX"
const UINT_FAST64_MAX = "UINT64_MAX"
const UINT_FAST8_MAX = "UINT8_MAX"
const UINT_LEAST16_MAX = "UINT16_MAX"
const UINT_LEAST32_MAX = "UINT32_MAX"
const UINT_LEAST64_MAX = "UINT64_MAX"
const UINT_LEAST8_MAX = "UINT8_MAX"
const WINT_MAX = "UINT32_MAX"
const WINT_MIN = 0
const WNOHANG = 1
const WREN_COMPUTED_GOTO = 0
const WREN_DEBUG_DUMP_COMPILED_CODE = 0
const WREN_DEBUG_GC_STRESS = 0
const WREN_DEBUG_TRACE_GC = 0
const WREN_DEBUG_TRACE_INSTRUCTIONS = 0
const WREN_DEBUG_TRACE_MEMORY = 0
const WREN_MAX_TEMP_ROOTS = 8
const WREN_NAN_TAGGING = 1
const WREN_OPT_META = 1
const WREN_OPT_RANDOM = 1
const WREN_VERSION_MAJOR = 0
const WREN_VERSION_MINOR = 4
const WREN_VERSION_PATCH = 0
const WREN_VERSION_STRING = "0.4.0"
const WUNTRACED = 2
const _GNU_SOURCE = 1
const _IOFBF = 0
const _IOLBF = 1
const _IONBF = 2
const _LP64 = 1
const _STDC_PREDEF_H = 1
const __ATOMIC_ACQUIRE = 2
const __ATOMIC_ACQ_REL = 4
const __ATOMIC_CONSUME = 1
const __ATOMIC_HLE_ACQUIRE = 65536
const __ATOMIC_HLE_RELEASE = 131072
const __ATOMIC_RELAXED = 0
const __ATOMIC_RELEASE = 3
const __ATOMIC_SEQ_CST = 5
const __BFLT16_DECIMAL_DIG__ = 4
const __BFLT16_DENORM_MIN__ = "9.18354961579912115600575419704879436e-41B"
const __BFLT16_DIG__ = 2
const __BFLT16_EPSILON__ = "7.81250000000000000000000000000000000e-3B"
const __BFLT16_HAS_DENORM__ = 1
const __BFLT16_HAS_INFINITY__ = 1
const __BFLT16_HAS_QUIET_NAN__ = 1
const __BFLT16_IS_IEC_60559__ = 0
const __BFLT16_MANT_DIG__ = 8
const __BFLT16_MAX_10_EXP__ = 38
const __BFLT16_MAX_EXP__ = 128
const __BFLT16_MAX__ = "3.38953138925153547590470800371487867e+38B"
const __BFLT16_MIN__ = "1.17549435082228750796873653722224568e-38B"
const __BFLT16_NORM_MAX__ = "3.38953138925153547590470800371487867e+38B"
const __BIGGEST_ALIGNMENT__ = 16
const __BIG_ENDIAN = 4321
const __BITINT_MAXWIDTH__ = 65535
const __BYTE_ORDER = 1234
const __BYTE_ORDER__ = "__ORDER_LITTLE_ENDIAN__"
const __CCGO__ = 1
const __CHAR_BIT__ = 8
const __DBL_DECIMAL_DIG__ = 17
const __DBL_DIG__ = 15
const __DBL_HAS_DENORM__ = 1
const __DBL_HAS_INFINITY__ = 1
const __DBL_HAS_QUIET_NAN__ = 1
const __DBL_IS_IEC_60559__ = 1
const __DBL_MANT_DIG__ = 53
const __DBL_MAX_10_EXP__ = 308
const __DBL_MAX_EXP__ = 1024
const __DEC128_EPSILON__ = 1e-33
const __DEC128_MANT_DIG__ = 34
const __DEC128_MAX_EXP__ = 6145
const __DEC128_MAX__ = "9.999999999999999999999999999999999E6144"
const __DEC128_MIN__ = 1e-6143
const __DEC128_SUBNORMAL_MIN__ = 0.000000000000000000000000000000001e-6143
const __DEC32_EPSILON__ = 1e-6
const __DEC32_MANT_DIG__ = 7
const __DEC32_MAX_EXP__ = 97
const __DEC32_MAX__ = 9.999999e96
const __DEC32_MIN__ = 1e-95
const __DEC32_SUBNORMAL_MIN__ = 0.000001e-95
const __DEC64_EPSILON__ = 1e-15
const __DEC64_MANT_DIG__ = 16
const __DEC64_MAX_EXP__ = 385
const __DEC64_MAX__ = "9.999999999999999E384"
const __DEC64_MIN__ = 1e-383
const __DEC64_SUBNORMAL_MIN__ = 0.000000000000001e-383
const __DECIMAL_BID_FORMAT__ = 1
const __DECIMAL_DIG__ = 21
const __DEC_EVAL_METHOD__ = 2
const __ELF__ = 1
const __FINITE_MATH_ONLY__ = 0
const __FLOAT_WORD_ORDER__ = "__ORDER_LITTLE_ENDIAN__"
const __FLT128_DECIMAL_DIG__ = 36
const __FLT128_DENORM_MIN__ = 6.47517511943802511092443895822764655e-4966
const __FLT128_DIG__ = 33
const __FLT128_EPSILON__ = 1.92592994438723585305597794258492732e-34
const __FLT128_HAS_DENORM__ = 1
const __FLT128_HAS_INFINITY__ = 1
const __FLT128_HAS_QUIET_NAN__ = 1
const __FLT128_IS_IEC_60559__ = 1
const __FLT128_MANT_DIG__ = 113
const __FLT128_MAX_10_EXP__ = 4932
const __FLT128_MAX_EXP__ = 16384
const __FLT128_MAX__ = "1.18973149535723176508575932662800702e+4932"
const __FLT128_MIN__ = 3.36210314311209350626267781732175260e-4932
const __FLT128_NORM_MAX__ = "1.18973149535723176508575932662800702e+4932"
const __FLT16_DECIMAL_DIG__ = 5
const __FLT16_DENORM_MIN__ = 5.96046447753906250000000000000000000e-8
const __FLT16_DIG__ = 3
const __FLT16_EPSILON__ = 9.76562500000000000000000000000000000e-4
const __FLT16_HAS_DENORM__ = 1
const __FLT16_HAS_INFINITY__ = 1
const __FLT16_HAS_QUIET_NAN__ = 1
const __FLT16_IS_IEC_60559__ = 1
const __FLT16_MANT_DIG__ = 11
const __FLT16_MAX_10_EXP__ = 4
const __FLT16_MAX_EXP__ = 16
const __FLT16_MAX__ = 6.55040000000000000000000000000000000e+4
const __FLT16_MIN__ = 6.10351562500000000000000000000000000e-5
const __FLT16_NORM_MAX__ = 6.55040000000000000000000000000000000e+4
const __FLT32X_DECIMAL_DIG__ = 17
const __FLT32X_DENORM_MIN__ = 4.94065645841246544176568792868221372e-324
const __FLT32X_DIG__ = 15
const __FLT32X_EPSILON__ = 2.22044604925031308084726333618164062e-16
const __FLT32X_HAS_DENORM__ = 1
const __FLT32X_HAS_INFINITY__ = 1
const __FLT32X_HAS_QUIET_NAN__ = 1
const __FLT32X_IS_IEC_60559__ = 1
const __FLT32X_MANT_DIG__ = 53
const __FLT32X_MAX_10_EXP__ = 308
const __FLT32X_MAX_EXP__ = 1024
const __FLT32X_MAX__ = 1.79769313486231570814527423731704357e+308
const __FLT32X_MIN__ = 2.22507385850720138309023271733240406e-308
const __FLT32X_NORM_MAX__ = 1.79769313486231570814527423731704357e+308
const __FLT32_DECIMAL_DIG__ = 9
const __FLT32_DENORM_MIN__ = 1.40129846432481707092372958328991613e-45
const __FLT32_DIG__ = 6
const __FLT32_EPSILON__ = 1.19209289550781250000000000000000000e-7
const __FLT32_HAS_DENORM__ = 1
const __FLT32_HAS_INFINITY__ = 1
const __FLT32_HAS_QUIET_NAN__ = 1
const __FLT32_IS_IEC_60559__ = 1
const __FLT32_MANT_DIG__ = 24
const __FLT32_MAX_10_EXP__ = 38
const __FLT32_MAX_EXP__ = 128
const __FLT32_MAX__ = 3.40282346638528859811704183484516925e+38
const __FLT32_MIN__ = 1.17549435082228750796873653722224568e-38
const __FLT32_NORM_MAX__ = 3.40282346638528859811704183484516925e+38
const __FLT64X_DECIMAL_DIG__ = 21
const __FLT64X_DENORM_MIN__ = 3.64519953188247460252840593361941982e-4951
const __FLT64X_DIG__ = 18
const __FLT64X_EPSILON__ = 1.08420217248550443400745280086994171e-19
const __FLT64X_HAS_DENORM__ = 1
const __FLT64X_HAS_INFINITY__ = 1
const __FLT64X_HAS_QUIET_NAN__ = 1
const __FLT64X_IS_IEC_60559__ = 1
const __FLT64X_MANT_DIG__ = 64
const __FLT64X_MAX_10_EXP__ = 4932
const __FLT64X_MAX_EXP__ = 16384
const __FLT64X_MAX__ = "1.18973149535723176502126385303097021e+4932"
const __FLT64X_MIN__ = 3.36210314311209350626267781732175260e-4932
const __FLT64X_NORM_MAX__ = "1.18973149535723176502126385303097021e+4932"
const __FLT64_DECIMAL_DIG__ = 17
const __FLT64_DENORM_MIN__ = 4.94065645841246544176568792868221372e-324
const __FLT64_DIG__ = 15
const __FLT64_EPSILON__ = 2.22044604925031308084726333618164062e-16
const __FLT64_HAS_DENORM__ = 1
const __FLT64_HAS_INFINITY__ = 1
const __FLT64_HAS_QUIET_NAN__ = 1
const __FLT64_IS_IEC_60559__ = 1
const __FLT64_MANT_DIG__ = 53
const __FLT64_MAX_10_EXP__ = 308
const __FLT64_MAX_EXP__ = 1024
const __FLT64_MAX__ = 1.79769313486231570814527423731704357e+308
const __FLT64_MIN__ = 2.22507385850720138309023271733240406e-308
const __FLT64_NORM_MAX__ = 1.79769313486231570814527423731704357e+308
const __FLT_DECIMAL_DIG__ = 9
const __FLT_DENORM_MIN__ = 1.40129846432481707092372958328991613e-45
const __FLT_DIG__ = 6
const __FLT_EPSILON__ = 1.19209289550781250000000000000000000e-7
const __FLT_EVAL_METHOD_TS_18661_3__ = 0
const __FLT_EVAL_METHOD__ = 0
const __FLT_HAS_DENORM__ = 1
const __FLT_HAS_INFINITY__ = 1
const __FLT_HAS_QUIET_NAN__ = 1
const __FLT_IS_IEC_60559__ = 1
const __FLT_MANT_DIG__ = 24
const __FLT_MAX_10_EXP__ = 38
const __FLT_MAX_EXP__ = 128
const __FLT_MAX__ = 3.40282346638528859811704183484516925e+38
const __FLT_MIN__ = 1.17549435082228750796873653722224568e-38
const __FLT_NORM_MAX__ = 3.40282346638528859811704183484516925e+38
const __FLT_RADIX__ = 2
const __FUNCTION__ = "__func__"
const __FXSR__ = 1
const __GCC_ASM_FLAG_OUTPUTS__ = 1
const __GCC_ATOMIC_BOOL_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR16_T_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR32_T_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR_LOCK_FREE = 2
const __GCC_ATOMIC_INT_LOCK_FREE = 2
const __GCC_ATOMIC_LLONG_LOCK_FREE = 2
const __GCC_ATOMIC_LONG_LOCK_FREE = 2
const __GCC_ATOMIC_POINTER_LOCK_FREE = 2
const __GCC_ATOMIC_SHORT_LOCK_FREE = 2
const __GCC_ATOMIC_TEST_AND_SET_TRUEVAL = 1
const __GCC_ATOMIC_WCHAR_T_LOCK_FREE = 2
const __GCC_CONSTRUCTIVE_SIZE = 64
const __GCC_DESTRUCTIVE_SIZE = 64
const __GCC_HAVE_DWARF2_CFI_ASM = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_1 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_2 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_4 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_8 = 1
const __GCC_IEC_559 = 2
const __GCC_IEC_559_COMPLEX = 2
const __GNUC_EXECUTION_CHARSET_NAME = "UTF-8"
const __GNUC_MINOR__ = 2
const __GNUC_PATCHLEVEL__ = 0
const __GNUC_STDC_INLINE__ = 1
const __GNUC_WIDE_EXECUTION_CHARSET_NAME = "UTF-32LE"
const __GNUC__ = 14
const __GXX_ABI_VERSION = 1019
const __HAVE_SPECULATION_SAFE_VALUE = 1
const __INT16_MAX__ = 0x7fff
const __INT32_MAX__ = 0x7fffffff
const __INT32_TYPE__ = "int"
const __INT64_MAX__ = 0x7fffffffffffffff
const __INT8_MAX__ = 0x7f
const __INTMAX_MAX__ = 0x7fffffffffffffff
const __INTMAX_WIDTH__ = 64
const __INTPTR_MAX__ = 0x7fffffffffffffff
const __INTPTR_WIDTH__ = 64
const __INT_FAST16_MAX__ = 0x7fffffffffffffff
const __INT_FAST16_WIDTH__ = 64
const __INT_FAST32_MAX__ = 0x7fffffffffffffff
const __INT_FAST32_WIDTH__ = 64
const __INT_FAST64_MAX__ = 0x7fffffffffffffff
const __INT_FAST64_WIDTH__ = 64
const __INT_FAST8_MAX__ = 0x7f
const __INT_FAST8_WIDTH__ = 8
const __INT_LEAST16_MAX__ = 0x7fff
const __INT_LEAST16_WIDTH__ = 16
const __INT_LEAST32_MAX__ = 0x7fffffff
const __INT_LEAST32_TYPE__ = "int"
const __INT_LEAST32_WIDTH__ = 32
const __INT_LEAST64_MAX__ = 0x7fffffffffffffff
const __INT_LEAST64_WIDTH__ = 64
const __INT_LEAST8_MAX__ = 0x7f
const __INT_LEAST8_WIDTH__ = 8
const __INT_MAX__ = 0x7fffffff
const __INT_WIDTH__ = 32
const __LDBL_DECIMAL_DIG__ = 21
const __LDBL_DENORM_MIN__ = 3.64519953188247460252840593361941982e-4951
const __LDBL_DIG__ = 18
const __LDBL_EPSILON__ = 1.08420217248550443400745280086994171e-19
const __LDBL_HAS_DENORM__ = 1
const __LDBL_HAS_INFINITY__ = 1
const __LDBL_HAS_QUIET_NAN__ = 1
const __LDBL_IS_IEC_60559__ = 1
const __LDBL_MANT_DIG__ = 64
const __LDBL_MAX_10_EXP__ = 4932
const __LDBL_MAX_EXP__ = 16384
const __LDBL_MAX__ = "1.18973149535723176502126385303097021e+4932"
const __LDBL_MIN__ = 3.36210314311209350626267781732175260e-4932
const __LDBL_NORM_MAX__ = "1.18973149535723176502126385303097021e+4932"
const __LITTLE_ENDIAN = 1234
const __LONG_LONG_MAX__ = 0x7fffffffffffffff
const __LONG_LONG_WIDTH__ = 64
const __LONG_MAX = 0x7fffffffffffffff
const __LONG_MAX__ = 0x7fffffffffffffff
const __LONG_WIDTH__ = 64
const __LP64__ = 1
const __MMX_WITH_SSE__ = 1
const __MMX__ = 1
const __NO_INLINE__ = 1
const __ORDER_BIG_ENDIAN__ = 4321
const __ORDER_LITTLE_ENDIAN__ = 1234
const __ORDER_PDP_ENDIAN__ = 3412
const __PIC__ = 2
const __PIE__ = 2
const __PRAGMA_REDEFINE_EXTNAME = 1
const __PRETTY_FUNCTION__ = "__func__"
const __PTRDIFF_MAX__ = 0x7fffffffffffffff
const __PTRDIFF_WIDTH__ = 64
const __SCHAR_MAX__ = 0x7f
const __SCHAR_WIDTH__ = 8
const __SEG_FS = 1
const __SEG_GS = 1
const __SHRT_MAX__ = 0x7fff
const __SHRT_WIDTH__ = 16
const __SIG_ATOMIC_MAX__ = 0x7fffffff
const __SIG_ATOMIC_TYPE__ = "int"
const __SIG_ATOMIC_WIDTH__ = 32
const __SIZEOF_DOUBLE__ = 8
const __SIZEOF_FLOAT128__ = 16
const __SIZEOF_FLOAT80__ = 16
const __SIZEOF_FLOAT__ = 4
const __SIZEOF_INT128__ = 16
const __SIZEOF_INT__ = 4
const __SIZEOF_LONG_DOUBLE__ = 8
const __SIZEOF_LONG_LONG__ = 8
const __SIZEOF_LONG__ = 8
const __SIZEOF_POINTER__ = 8
const __SIZEOF_PTRDIFF_T__ = 8
const __SIZEOF_SHORT__ = 2
const __SIZEOF_SIZE_T__ = 8
const __SIZEOF_WCHAR_T__ = 4
const __SIZEOF_WINT_T__ = 4
const __SIZE_MAX__ = 0xffffffffffffffff
const __SIZE_WIDTH__ = 64
const __SSE2_MATH__ = 1
const __SSE2__ = 1
const __SSE_MATH__ = 1
const __SSE__ = 1
const __STDC_HOSTED__ = 1
const __STDC_IEC_559_COMPLEX__ = 1
const __STDC_IEC_559__ = 1
const __STDC_IEC_60559_BFP__ = 201404
const __STDC_IEC_60559_COMPLEX__ = 201404
const __STDC_ISO_10646__ = 201706
const __STDC_UTF_16__ = 1
const __STDC_UTF_32__ = 1
const __STDC_VERSION__ = 201710
const __STDC__ = 1
const __UINT16_MAX__ = 0xffff
const __UINT32_MAX__ = 0xffffffff
const __UINT64_MAX__ = 0xffffffffffffffff
const __UINT8_MAX__ = 0xff
const __UINTMAX_MAX__ = 0xffffffffffffffff
const __UINTPTR_MAX__ = 0xffffffffffffffff
const __UINT_FAST16_MAX__ = 0xffffffffffffffff
const __UINT_FAST32_MAX__ = 0xffffffffffffffff
const __UINT_FAST64_MAX__ = 0xffffffffffffffff
const __UINT_FAST8_MAX__ = 0xff
const __UINT_LEAST16_MAX__ = 0xffff
const __UINT_LEAST32_MAX__ = 0xffffffff
const __UINT_LEAST64_MAX__ = 0xffffffffffffffff
const __UINT_LEAST8_MAX__ = 0xff
const __USE_TIME_BITS64 = 1
const __VERSION__ = "14.2.0"
const __WCHAR_MAX__ = 0x7fffffff
const __WCHAR_TYPE__ = "int"
const __WCHAR_WIDTH__ = 32
const __WINT_MAX__ = 0xffffffff
const __WINT_MIN__ = 0
const __WINT_WIDTH__ = 32
const __amd64 = 1
const __amd64__ = 1
const __bool_true_false_are_defined = 1
const __code_model_small__ = 1
const __gnu_linux__ = 1
const __inline = "inline"
const __k8 = 1
const __k8__ = 1
const __linux = 1
const __linux__ = 1
const __pic__ = 2
const __pie__ = 2
const __restrict = "restrict"
const __restrict_arr = "restrict"
const __unix = 1
const __unix__ = 1
const __x86_64 = 1
const __x86_64__ = 1
const alloca = "__builtin_alloca"
const bool1 = "_Bool"
const false1 = 0
const linux = 1
const math_errhandling = 2
const true1 = 1
const unix = 1

type __builtin_va_list = uintptr

type __predefined_size_t = uint64

type __predefined_wchar_t = int32

type __predefined_ptrdiff_t = int64

type size_t = uint64

type ssize_t = int64

type off_t = int64

type va_list = uintptr

type __isoc_va_list = uintptr

type fpos_t = struct {
	F__lldata [0]int64
	F__align  [0]float64
	F__opaque [16]uint8
}

type _G_fpos64_t = fpos_t

type cookie_io_functions_t = struct {
	Fread   uintptr
	Fwrite  uintptr
	Fseek   uintptr
	Fclose1 uintptr
}

type _IO_cookie_io_functions_t = cookie_io_functions_t

type locale_t = uintptr

type uintptr_t = uint64

type intptr_t = int64

type int8_t = int8

type int16_t = int16

type int32_t = int32

type int64_t = int64

type intmax_t = int64

type uint8_t = uint8

type uint16_t = uint16

type uint32_t = uint32

type uint64_t = uint64

type uintmax_t = uint64

type int_fast8_t = int8

type int_fast64_t = int64

type int_least8_t = int8

type int_least16_t = int16

type int_least32_t = int32

type int_least64_t = int64

type uint_fast8_t = uint8

type uint_fast64_t = uint64

type uint_least8_t = uint8

type uint_least16_t = uint16

type uint_least32_t = uint32

type uint_least64_t = uint64

type int_fast16_t = int32

type int_fast32_t = int32

type uint_fast16_t = uint32

type uint_fast32_t = uint32

type wchar_t = uint32

type div_t = struct {
	Fquot int32
	Frem  int32
}

type ldiv_t = struct {
	Fquot int64
	Frem  int64
}

type lldiv_t = struct {
	Fquot int64
	Frem  int64
}

type WrenVM = struct {
	FboolClass      uintptr
	FclassClass     uintptr
	FfiberClass     uintptr
	FfnClass        uintptr
	FlistClass      uintptr
	FmapClass       uintptr
	FnullClass      uintptr
	FnumClass       uintptr
	FobjectClass    uintptr
	FrangeClass     uintptr
	FstringClass    uintptr
	Ffiber          uintptr
	Fmodules        uintptr
	FlastModule     uintptr
	FbytesAllocated size_t
	FnextGC         size_t
	Ffirst          uintptr
	Fgray           uintptr
	FgrayCount      int32
	FgrayCapacity   int32
	FtempRoots      [8]uintptr
	FnumTempRoots   int32
	Fhandles        uintptr
	FapiStack       uintptr
	Fconfig         WrenConfiguration
	Fcompiler       uintptr
	FmethodNames    SymbolTable
}

type WrenHandle = struct {
	Fvalue Value
	Fprev  uintptr
	Fnext  uintptr
}

type WrenReallocateFn = uintptr

type WrenForeignMethodFn = uintptr

type WrenFinalizerFn = uintptr

type WrenResolveModuleFn = uintptr

type WrenLoadModuleResult1 = struct {
	Fsource     uintptr
	FonComplete WrenLoadModuleCompleteFn
	FuserData   uintptr
}

type WrenLoadModuleCompleteFn = uintptr

type WrenLoadModuleResult = struct {
	Fsource     uintptr
	FonComplete WrenLoadModuleCompleteFn
	FuserData   uintptr
}

type WrenLoadModuleFn = uintptr

type WrenBindForeignMethodFn = uintptr

type WrenWriteFn = uintptr

type WrenErrorType = int32

const WREN_ERROR_COMPILE = 0
const WREN_ERROR_RUNTIME = 1
const WREN_ERROR_STACK_TRACE = 2

type WrenErrorFn = uintptr

type WrenForeignClassMethods = struct {
	Fallocate WrenForeignMethodFn
	Ffinalize WrenFinalizerFn
}

type WrenBindForeignClassFn = uintptr

type WrenConfiguration = struct {
	FreallocateFn        WrenReallocateFn
	FresolveModuleFn     WrenResolveModuleFn
	FloadModuleFn        WrenLoadModuleFn
	FbindForeignMethodFn WrenBindForeignMethodFn
	FbindForeignClassFn  WrenBindForeignClassFn
	FwriteFn             WrenWriteFn
	FerrorFn             WrenErrorFn
	FinitialHeapSize     size_t
	FminHeapSize         size_t
	FheapGrowthPercent   int32
	FuserData            uintptr
}

type WrenInterpretResult = int32

const WREN_RESULT_SUCCESS = 0
const WREN_RESULT_COMPILE_ERROR = 1
const WREN_RESULT_RUNTIME_ERROR = 2

type WrenType = int32

const WREN_TYPE_BOOL = 0
const WREN_TYPE_NUM = 1
const WREN_TYPE_FOREIGN = 2
const WREN_TYPE_LIST = 3
const WREN_TYPE_MAP = 4
const WREN_TYPE_NULL = 5
const WREN_TYPE_STRING = 6
const WREN_TYPE_UNKNOWN = 7

type float_t = float32

type double_t = float64

func __FLOAT_BITS(tls *libc.TLS, __f float32) (r uint32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint32
		F__f float32
	}
	*(*float32)(unsafe.Pointer(bp)) = __f
	return *(*uint32)(unsafe.Pointer(bp))
}

func __DOUBLE_BITS(tls *libc.TLS, __f float64) (r uint64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint64
		F__f float64
	}
	*(*float64)(unsafe.Pointer(bp)) = __f
	return *(*uint64)(unsafe.Pointer(bp))
}

func __islessf(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __isless(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessl(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessequalf(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequal(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequall(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessgreaterf(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreater(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreaterl(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __isgreaterf(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreater(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterl(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterequalf(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequal(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequall(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

type WrenDoubleBits = struct {
	Fbits32 [0][2]uint32_t
	Fnum    [0]float64
	Fbits64 uint64_t
}

func wrenDoubleFromBits(tls *libc.TLS, bits uint64_t) (r float64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*uint64_t)(unsafe.Pointer(bp)) = bits
	return *(*float64)(unsafe.Pointer(bp))
}

func wrenDoubleToBits(tls *libc.TLS, num float64) (r uint64_t) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*float64)(unsafe.Pointer(bp)) = num
	return *(*uint64_t)(unsafe.Pointer(bp))
}

type ObjString = struct {
	Fobj    Obj
	Flength uint32_t
	Fhash   uint32_t
}

type sObjString = ObjString

type ByteBuffer = struct {
	Fdata     uintptr
	Fcount    int32
	Fcapacity int32
}

type IntBuffer = struct {
	Fdata     uintptr
	Fcount    int32
	Fcapacity int32
}

type StringBuffer = struct {
	Fdata     uintptr
	Fcount    int32
	Fcapacity int32
}

type SymbolTable = struct {
	Fdata     uintptr
	Fcount    int32
	Fcapacity int32
}

type ObjType = int32

const OBJ_CLASS = 0
const OBJ_CLOSURE = 1
const OBJ_FIBER = 2
const OBJ_FN = 3
const OBJ_FOREIGN = 4
const OBJ_INSTANCE = 5
const OBJ_LIST = 6
const OBJ_MAP = 7
const OBJ_MODULE = 8
const OBJ_RANGE = 9
const OBJ_STRING = 10
const OBJ_UPVALUE = 11

type ObjClass = struct {
	Fobj        Obj
	Fsuperclass uintptr
	FnumFields  int32
	Fmethods    MethodBuffer
	Fname       uintptr
	Fattributes Value
}

type sObjClass = ObjClass

type Obj = struct {
	Ftype1    ObjType
	FisDark   uint8
	FclassObj uintptr
	Fnext     uintptr
}

type sObj = Obj

type Value = uint64

type ValueBuffer = struct {
	Fdata     uintptr
	Fcount    int32
	Fcapacity int32
}

type ObjUpvalue = struct {
	Fobj    Obj
	Fvalue  uintptr
	Fclosed Value
	Fnext   uintptr
}

type sObjUpvalue = ObjUpvalue

type Primitive = uintptr

type FnDebug = struct {
	Fname        uintptr
	FsourceLines IntBuffer
}

type ObjModule = struct {
	Fobj           Obj
	Fvariables     ValueBuffer
	FvariableNames SymbolTable
	Fname          uintptr
}

type ObjFn = struct {
	Fobj         Obj
	Fcode        ByteBuffer
	Fconstants   ValueBuffer
	Fmodule      uintptr
	FmaxSlots    int32
	FnumUpvalues int32
	Farity       int32
	Fdebug       uintptr
}

type ObjClosure = struct {
	Fobj Obj
	Ffn  uintptr
}

type CallFrame = struct {
	Fip         uintptr
	Fclosure    uintptr
	FstackStart uintptr
}

type FiberState = int32

const FIBER_TRY = 0
const FIBER_ROOT = 1
const FIBER_OTHER = 2

type ObjFiber = struct {
	Fobj           Obj
	Fstack         uintptr
	FstackTop      uintptr
	FstackCapacity int32
	Fframes        uintptr
	FnumFrames     int32
	FframeCapacity int32
	FopenUpvalues  uintptr
	Fcaller        uintptr
	Ferror1        Value
	Fstate         FiberState
}

type sObjFiber = ObjFiber

type MethodType = int32

const METHOD_PRIMITIVE = 0
const METHOD_FUNCTION_CALL = 1
const METHOD_FOREIGN = 2
const METHOD_BLOCK = 3
const METHOD_NONE = 4

type Method = struct {
	Ftype1 MethodType
	Fas    struct {
		Fforeign   [0]WrenForeignMethodFn
		Fclosure   [0]uintptr
		Fprimitive Primitive
	}
}

type MethodBuffer = struct {
	Fdata     uintptr
	Fcount    int32
	Fcapacity int32
}

type ObjForeign = struct {
	Fobj Obj
}

type ObjInstance = struct {
	Fobj Obj
}

type ObjList = struct {
	Fobj      Obj
	Felements ValueBuffer
}

type MapEntry = struct {
	Fkey   Value
	Fvalue Value
}

type ObjMap = struct {
	Fobj      Obj
	Fcapacity uint32_t
	Fcount    uint32_t
	Fentries  uintptr
}

type ObjRange = struct {
	Fobj         Obj
	Ffrom        float64
	Fto          float64
	FisInclusive uint8
}

func wrenAppendCallFrame(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, stackStart uintptr) {
	var frame, v2 uintptr
	var v1 int32
	_, _, _ = frame, v1, v2
	v2 = fiber + 56
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2))++
	frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr(v1)*24
	(*CallFrame)(unsafe.Pointer(frame)).FstackStart = stackStart
	(*CallFrame)(unsafe.Pointer(frame)).Fclosure = closure
	(*CallFrame)(unsafe.Pointer(frame)).Fip = (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).Fcode.Fdata
}

func wrenHasError(tls *libc.TLS, fiber uintptr) (r uint8) {
	return libc.BoolUint8(!((*ObjFiber)(unsafe.Pointer(fiber)).Ferror1 == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))))
}

func wrenStringEqualsCString(tls *libc.TLS, a uintptr, b uintptr, length size_t) (r uint8) {
	return libc.BoolUint8(uint64((*ObjString)(unsafe.Pointer(a)).Flength) == length && libc.Xmemcmp(tls, a+32, b, length) == 0)
}

func wrenValuesSame(tls *libc.TLS, a Value, b Value) (r uint8) {
	return libc.BoolUint8(a == b)
}

func wrenIsBool(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)))
}

func wrenIsObjType(tls *libc.TLS, value Value, type1 ObjType) (r uint8) {
	return libc.BoolUint8(value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) && (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Ftype1 == type1)
}

func wrenObjectToValue(tls *libc.TLS, obj uintptr) (r Value) {
	return libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000) | uint64(obj)
}

func wrenValueToNum(tls *libc.TLS, value Value) (r float64) {
	return wrenDoubleFromBits(tls, value)
}

func wrenNumToValue(tls *libc.TLS, num float64) (r Value) {
	return wrenDoubleToBits(tls, num)
}

func wrenMapIsValidKey(tls *libc.TLS, arg Value) (r uint8) {
	return libc.BoolUint8(wrenIsBool(tls, arg) != 0 || wrenIsObjType(tls, arg, int32(OBJ_CLASS)) != 0 || arg == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) || arg&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) || wrenIsObjType(tls, arg, int32(OBJ_RANGE)) != 0 || wrenIsObjType(tls, arg, int32(OBJ_STRING)) != 0)
}

type Compiler = struct {
	Fparser         uintptr
	Fparent         uintptr
	Flocals         [256]Local
	FnumLocals      int32
	Fupvalues       [256]CompilerUpvalue
	FscopeDepth     int32
	FnumSlots       int32
	Floop           uintptr
	FenclosingClass uintptr
	Ffn             uintptr
	Fconstants      uintptr
	FisInitializer  uint8
	FnumAttributes  int32
	Fattributes     uintptr
}

type sCompiler = Compiler

type Code = int32

const CODE_CONSTANT = 0
const CODE_NULL = 1
const CODE_FALSE = 2
const CODE_TRUE = 3
const CODE_LOAD_LOCAL_0 = 4
const CODE_LOAD_LOCAL_1 = 5
const CODE_LOAD_LOCAL_2 = 6
const CODE_LOAD_LOCAL_3 = 7
const CODE_LOAD_LOCAL_4 = 8
const CODE_LOAD_LOCAL_5 = 9
const CODE_LOAD_LOCAL_6 = 10
const CODE_LOAD_LOCAL_7 = 11
const CODE_LOAD_LOCAL_8 = 12
const CODE_LOAD_LOCAL = 13
const CODE_STORE_LOCAL = 14
const CODE_LOAD_UPVALUE = 15
const CODE_STORE_UPVALUE = 16
const CODE_LOAD_MODULE_VAR = 17
const CODE_STORE_MODULE_VAR = 18
const CODE_LOAD_FIELD_THIS = 19
const CODE_STORE_FIELD_THIS = 20
const CODE_LOAD_FIELD = 21
const CODE_STORE_FIELD = 22
const CODE_POP = 23
const CODE_CALL_0 = 24
const CODE_CALL_1 = 25
const CODE_CALL_2 = 26
const CODE_CALL_3 = 27
const CODE_CALL_4 = 28
const CODE_CALL_5 = 29
const CODE_CALL_6 = 30
const CODE_CALL_7 = 31
const CODE_CALL_8 = 32
const CODE_CALL_9 = 33
const CODE_CALL_10 = 34
const CODE_CALL_11 = 35
const CODE_CALL_12 = 36
const CODE_CALL_13 = 37
const CODE_CALL_14 = 38
const CODE_CALL_15 = 39
const CODE_CALL_16 = 40
const CODE_SUPER_0 = 41
const CODE_SUPER_1 = 42
const CODE_SUPER_2 = 43
const CODE_SUPER_3 = 44
const CODE_SUPER_4 = 45
const CODE_SUPER_5 = 46
const CODE_SUPER_6 = 47
const CODE_SUPER_7 = 48
const CODE_SUPER_8 = 49
const CODE_SUPER_9 = 50
const CODE_SUPER_10 = 51
const CODE_SUPER_11 = 52
const CODE_SUPER_12 = 53
const CODE_SUPER_13 = 54
const CODE_SUPER_14 = 55
const CODE_SUPER_15 = 56
const CODE_SUPER_16 = 57
const CODE_JUMP = 58
const CODE_LOOP = 59
const CODE_JUMP_IF = 60
const CODE_AND = 61
const CODE_OR = 62
const CODE_CLOSE_UPVALUE = 63
const CODE_RETURN = 64
const CODE_CLOSURE = 65
const CODE_CONSTRUCT = 66
const CODE_FOREIGN_CONSTRUCT = 67
const CODE_CLASS = 68
const CODE_END_CLASS = 69
const CODE_FOREIGN_CLASS = 70
const CODE_METHOD_INSTANCE = 71
const CODE_METHOD_STATIC = 72
const CODE_END_MODULE = 73
const CODE_IMPORT_MODULE = 74
const CODE_IMPORT_VARIABLE = 75
const CODE_END = 76

type WrenHandle1 = struct {
	Fvalue Value
	Fprev  uintptr
	Fnext  uintptr
}

type WrenVM1 = struct {
	FboolClass      uintptr
	FclassClass     uintptr
	FfiberClass     uintptr
	FfnClass        uintptr
	FlistClass      uintptr
	FmapClass       uintptr
	FnullClass      uintptr
	FnumClass       uintptr
	FobjectClass    uintptr
	FrangeClass     uintptr
	FstringClass    uintptr
	Ffiber          uintptr
	Fmodules        uintptr
	FlastModule     uintptr
	FbytesAllocated size_t
	FnextGC         size_t
	Ffirst          uintptr
	Fgray           uintptr
	FgrayCount      int32
	FgrayCapacity   int32
	FtempRoots      [8]uintptr
	FnumTempRoots   int32
	Fhandles        uintptr
	FapiStack       uintptr
	Fconfig         WrenConfiguration
	Fcompiler       uintptr
	FmethodNames    SymbolTable
}

func wrenCallFunction(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, numArgs int32) {
	var max, needed, stackSize int32
	_, _, _ = max, needed, stackSize
	if (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames+int32(1) > (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity {
		max = (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity * int32(2)
		(*ObjFiber)(unsafe.Pointer(fiber)).Fframes = XwrenReallocate(tls, vm, (*ObjFiber)(unsafe.Pointer(fiber)).Fframes, uint64(24)*libc.Uint64FromInt32((*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity), uint64(24)*libc.Uint64FromInt32(max))
		(*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity = max
	}
	stackSize = int32((int64((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop) - int64((*ObjFiber)(unsafe.Pointer(fiber)).Fstack)) / 8)
	needed = stackSize + (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).FmaxSlots
	XwrenEnsureStack(tls, vm, fiber, needed)
	wrenAppendCallFrame(tls, vm, fiber, closure, (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop-uintptr(numArgs)*8)
}

func wrenGetClassInline(tls *libc.TLS, vm uintptr, value Value) (r uintptr) {
	if value&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	}
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		return (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).FclassObj
	}
	switch libc.Int32FromUint64(value & libc.Uint64FromInt32(libc.Int32FromInt32(MASK_TAG))) {
	case int32(TAG_FALSE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case TAG_NAN:
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	case int32(TAG_NULL):
		return (*WrenVM)(unsafe.Pointer(vm)).FnullClass
	case int32(TAG_TRUE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case int32(TAG_UNDEFINED):
		libc.X__builtin_unreachable(tls)
	}
	libc.X__builtin_unreachable(tls)
	return libc.UintptrFromInt32(0)
}

func wrenIsLocalName(tls *libc.TLS, name uintptr) (r uint8) {
	return libc.BoolUint8(libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) >= int32('a') && libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) <= int32('z'))
}

func wrenIsFalsyValue(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)))
}

// This is written in bottom-up order, so the tokenization comes first, then
// parsing/code generation. This minimizes the number of explicit forward
// declarations needed.

// The maximum number of local (i.e. not module level) variables that can be
// declared in a single function, method, or chunk of top level code. This is
// the maximum number of variables in scope at one time, and spans block scopes.
//
// Note that this limitation is also explicit in the bytecode. Since
// `CODE_LOAD_LOCAL` and `CODE_STORE_LOCAL` use a single argument byte to
// identify the local, only 256 can be in scope at one time.

// The maximum number of upvalues (i.e. variables from enclosing functions)
// that a function can close over.

// The maximum number of distinct constants that a function can contain. This
// value is explicit in the bytecode since `CODE_CONSTANT` only takes a single
// two-byte argument.

// The maximum distance a CODE_JUMP or CODE_JUMP_IF instruction can move the
// instruction pointer.

// The maximum depth that interpolation can nest. For example, this string has
// three levels:
//
//      "outside %(one + "%(two + "%(three)")")"

// The buffer size used to format a compile error message, excluding the header
// with the module name and error location. Using a hardcoded buffer for this
// is kind of hairy, but fortunately we can control what the longest possible
// message is and handle that. Ideally, we'd use `snprintf()`, but that's not
// available in standard C++98.

type TokenType = int32

const TOKEN_LEFT_PAREN = 0
const TOKEN_RIGHT_PAREN = 1
const TOKEN_LEFT_BRACKET = 2
const TOKEN_RIGHT_BRACKET = 3
const TOKEN_LEFT_BRACE = 4
const TOKEN_RIGHT_BRACE = 5
const TOKEN_COLON = 6
const TOKEN_DOT = 7
const TOKEN_DOTDOT = 8
const TOKEN_DOTDOTDOT = 9
const TOKEN_COMMA = 10
const TOKEN_STAR = 11
const TOKEN_SLASH = 12
const TOKEN_PERCENT = 13
const TOKEN_HASH = 14
const TOKEN_PLUS = 15
const TOKEN_MINUS = 16
const TOKEN_LTLT = 17
const TOKEN_GTGT = 18
const TOKEN_PIPE = 19
const TOKEN_PIPEPIPE = 20
const TOKEN_CARET = 21
const TOKEN_AMP = 22
const TOKEN_AMPAMP = 23
const TOKEN_BANG = 24
const TOKEN_TILDE = 25
const TOKEN_QUESTION = 26
const TOKEN_EQ = 27
const TOKEN_LT = 28
const TOKEN_GT = 29
const TOKEN_LTEQ = 30
const TOKEN_GTEQ = 31
const TOKEN_EQEQ = 32
const TOKEN_BANGEQ = 33
const TOKEN_BREAK = 34
const TOKEN_CONTINUE = 35
const TOKEN_CLASS = 36
const TOKEN_CONSTRUCT = 37
const TOKEN_ELSE = 38
const TOKEN_FALSE = 39
const TOKEN_FOR = 40
const TOKEN_FOREIGN = 41
const TOKEN_IF = 42
const TOKEN_IMPORT = 43
const TOKEN_AS = 44
const TOKEN_IN = 45
const TOKEN_IS = 46
const TOKEN_NULL = 47
const TOKEN_RETURN = 48
const TOKEN_STATIC = 49
const TOKEN_SUPER = 50
const TOKEN_THIS = 51
const TOKEN_TRUE = 52
const TOKEN_VAR = 53
const TOKEN_WHILE = 54
const TOKEN_FIELD = 55
const TOKEN_STATIC_FIELD = 56
const TOKEN_NAME = 57
const TOKEN_NUMBER = 58
const

// A string literal without any interpolation, or the last section of a
// string following the last interpolated expression.
TOKEN_STRING = 59
const

// A portion of a string literal preceding an interpolated expression. This
// string:
//
//	"a %(b) c %(d) e"
//
// is tokenized to:
//
//	TOKEN_INTERPOLATION "a "
//	TOKEN_NAME          b
//	TOKEN_INTERPOLATION " c "
//	TOKEN_NAME          d
//	TOKEN_STRING        " e"
TOKEN_INTERPOLATION = 60
const TOKEN_LINE = 61
const TOKEN_ERROR = 62
const TOKEN_EOF = 63

type Token = struct {
	Ftype1  TokenType
	Fstart  uintptr
	Flength int32
	Fline   int32
	Fvalue  Value
}

type Parser = struct {
	Fvm          uintptr
	Fmodule      uintptr
	Fsource      uintptr
	FtokenStart  uintptr
	FcurrentChar uintptr
	FcurrentLine int32
	Fnext        Token
	Fcurrent     Token
	Fprevious    Token
	Fparens      [8]int32
	FnumParens   int32
	FprintErrors uint8
	FhasError    uint8
}

type Local = struct {
	Fname      uintptr
	Flength    int32
	Fdepth     int32
	FisUpvalue uint8
}

type CompilerUpvalue = struct {
	FisLocal uint8
	Findex   int32
}

// C documentation
//
//	// Bookkeeping information for the current loop being compiled.
type Loop = struct {
	Fstart      int32
	FexitJump   int32
	Fbody       int32
	FscopeDepth int32
	Fenclosing  uintptr
}

// C documentation
//
//	// Bookkeeping information for the current loop being compiled.
type sLoop = Loop

// C documentation
//
//	// The different signature syntaxes for different kinds of methods.
type SignatureType = int32

const
// A name followed by a (possibly empty) parenthesized parameter list. Also
// used for binary operators.
SIG_METHOD = 0
const

// Just a name. Also used for unary operators.
SIG_GETTER = 1
const

// A name followed by "=".
SIG_SETTER = 2
const

// A square bracketed parameter list.
SIG_SUBSCRIPT = 3
const

// A square bracketed parameter list followed by "=".
SIG_SUBSCRIPT_SETTER = 4
const

// A constructor initializer function. This has a distinct signature to
// prevent it from being invoked directly outside of the constructor on the
// metaclass.
SIG_INITIALIZER = 5

type Signature = struct {
	Fname   uintptr
	Flength int32
	Ftype1  SignatureType
	Farity  int32
}

// C documentation
//
//	// Bookkeeping information for compiling a class definition.
type ClassInfo = struct {
	Fname             uintptr
	FclassAttributes  uintptr
	FmethodAttributes uintptr
	Ffields           SymbolTable
	Fmethods          IntBuffer
	FstaticMethods    IntBuffer
	FisForeign        uint8
	FinStatic         uint8
	Fsignature        uintptr
}

// C documentation
//
//	// Describes where a variable is declared.
type Scope = int32

const
// A local variable in the current function.
SCOPE_LOCAL = 0
const

// A local variable declared in an enclosing function.
SCOPE_UPVALUE = 1
const

// A top-level module variable.
SCOPE_MODULE = 2

// C documentation
//
//	// A reference to a variable and the scope where it is defined. This contains
//	// enough information to emit correct code to load or store the variable.
type Variable = struct {
	Findex int32
	Fscope Scope
}

// C documentation
//
//	// The stack effect of each opcode. The index in the array is the opcode, and
//	// the value is the stack effect of that instruction.
var stackEffects = [77]int32{
	0:  int32(1),
	1:  int32(1),
	2:  int32(1),
	3:  int32(1),
	4:  int32(1),
	5:  int32(1),
	6:  int32(1),
	7:  int32(1),
	8:  int32(1),
	9:  int32(1),
	10: int32(1),
	11: int32(1),
	12: int32(1),
	13: int32(1),
	15: int32(1),
	17: int32(1),
	19: int32(1),
	22: -int32(1),
	23: -int32(1),
	25: -int32(1),
	26: -int32(2),
	27: -int32(3),
	28: -int32(4),
	29: -int32(5),
	30: -int32(6),
	31: -int32(7),
	32: -int32(8),
	33: -int32(9),
	34: -int32(10),
	35: -int32(11),
	36: -int32(12),
	37: -int32(13),
	38: -int32(14),
	39: -int32(15),
	40: -int32(16),
	42: -int32(1),
	43: -int32(2),
	44: -int32(3),
	45: -int32(4),
	46: -int32(5),
	47: -int32(6),
	48: -int32(7),
	49: -int32(8),
	50: -int32(9),
	51: -int32(10),
	52: -int32(11),
	53: -int32(12),
	54: -int32(13),
	55: -int32(14),
	56: -int32(15),
	57: -int32(16),
	60: -int32(1),
	61: -int32(1),
	62: -int32(1),
	63: -int32(1),
	65: int32(1),
	68: -int32(1),
	69: -int32(2),
	70: -int32(1),
	71: -int32(2),
	72: -int32(2),
	73: int32(1),
	74: int32(1),
	75: int32(1),
}

func printError(tls *libc.TLS, parser uintptr, line int32, label uintptr, format uintptr, args va_list) {
	bp := tls.Alloc(176)
	defer tls.Free(176)
	var length int32
	var module, module_name, v1 uintptr
	var _ /* message at bp+0 */ [159]uint8
	_, _, _, _ = length, module, module_name, v1
	(*Parser)(unsafe.Pointer(parser)).FhasError = uint8(true1)
	if !((*Parser)(unsafe.Pointer(parser)).FprintErrors != 0) {
		return
	}
	// Only report errors if there is a WrenErrorFn to handle them.
	if (*WrenVM)(unsafe.Pointer((*Parser)(unsafe.Pointer(parser)).Fvm)).Fconfig.FerrorFn == libc.UintptrFromInt32(0) {
		return
	}
	length = libc.Xsprintf(tls, bp, __ccgo_ts+52, libc.VaList(bp+168, label))
	length += libc.Xvsprintf(tls, bp+uintptr(length), format, args)
	module = (*ObjModule)(unsafe.Pointer((*Parser)(unsafe.Pointer(parser)).Fmodule)).Fname
	if module != 0 {
		v1 = module + 32
	} else {
		v1 = __ccgo_ts + 57
	}
	module_name = v1
	(*(*func(*libc.TLS, uintptr, WrenErrorType, uintptr, int32, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*WrenVM)(unsafe.Pointer((*Parser)(unsafe.Pointer(parser)).Fvm)).Fconfig.FerrorFn})))(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, int32(WREN_ERROR_COMPILE), module_name, line, bp)
}

// C documentation
//
//	// Outputs a lexical error.
func lexError(tls *libc.TLS, parser uintptr, format uintptr, va uintptr) {
	var args va_list
	_ = args
	args = va
	printError(tls, parser, (*Parser)(unsafe.Pointer(parser)).FcurrentLine, __ccgo_ts+67, format, args)
	_ = args
}

// C documentation
//
//	// Outputs a compile or syntax error. This also marks the compilation as having
//	// an error, which ensures that the resulting code will be discarded and never
//	// run. This means that after calling error(), it's fine to generate whatever
//	// invalid bytecode you want since it won't be used.
//	//
//	// You'll note that most places that call error() continue to parse and compile
//	// after that. That's so that we can try to find as many compilation errors in
//	// one pass as possible instead of just bailing at the first one.
func error1(tls *libc.TLS, compiler uintptr, format uintptr, va uintptr) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var args va_list
	var token uintptr
	var _ /* label at bp+0 */ [79]uint8
	_, _ = args, token
	token = (*Compiler)(unsafe.Pointer(compiler)).Fparser + 112
	// If the parse error was caused by an error token, the lexer has already
	// reported it.
	if (*Token)(unsafe.Pointer(token)).Ftype1 == int32(TOKEN_ERROR) {
		return
	}
	args = va
	if (*Token)(unsafe.Pointer(token)).Ftype1 == int32(TOKEN_LINE) {
		printError(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparser, (*Token)(unsafe.Pointer(token)).Fline, __ccgo_ts+73, format, args)
	} else {
		if (*Token)(unsafe.Pointer(token)).Ftype1 == int32(TOKEN_EOF) {
			printError(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparser, (*Token)(unsafe.Pointer(token)).Fline, __ccgo_ts+90, format, args)
		} else {
			if (*Token)(unsafe.Pointer(token)).Flength <= int32(MAX_VARIABLE_NAME) {
				libc.Xsprintf(tls, bp, __ccgo_ts+111, libc.VaList(bp+88, (*Token)(unsafe.Pointer(token)).Flength, (*Token)(unsafe.Pointer(token)).Fstart))
			} else {
				libc.Xsprintf(tls, bp, __ccgo_ts+127, libc.VaList(bp+88, int32(MAX_VARIABLE_NAME), (*Token)(unsafe.Pointer(token)).Fstart))
			}
			printError(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparser, (*Token)(unsafe.Pointer(token)).Fline, bp, format, args)
		}
	}
	_ = args
}

// C documentation
//
//	// Adds [constant] to the constant pool and returns its index.
func addConstant(tls *libc.TLS, compiler uintptr, constant Value) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var existing Value
	_ = existing
	if (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).FhasError != 0 {
		return -int32(1)
	}
	// See if we already have a constant for the value. If so, reuse it.
	if (*Compiler)(unsafe.Pointer(compiler)).Fconstants != libc.UintptrFromInt32(0) {
		existing = XwrenMapGet(tls, (*Compiler)(unsafe.Pointer(compiler)).Fconstants, constant)
		if existing&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
			return int32(wrenValueToNum(tls, existing))
		}
	}
	// It's a new constant.
	if (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fconstants.Fcount < libc.Int32FromInt32(1)<<libc.Int32FromInt32(16) {
		if constant&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
			XwrenPushRoot(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, uintptr(constant & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
		}
		XwrenValueBufferWrite(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, (*Compiler)(unsafe.Pointer(compiler)).Ffn+40, constant)
		if constant&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
			XwrenPopRoot(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm)
		}
		if (*Compiler)(unsafe.Pointer(compiler)).Fconstants == libc.UintptrFromInt32(0) {
			(*Compiler)(unsafe.Pointer(compiler)).Fconstants = XwrenNewMap(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm)
		}
		XwrenMapSet(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, (*Compiler)(unsafe.Pointer(compiler)).Fconstants, constant, wrenNumToValue(tls, float64((*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fconstants.Fcount-int32(1))))
	} else {
		error1(tls, compiler, __ccgo_ts+146, libc.VaList(bp+8, libc.Int32FromInt32(1)<<libc.Int32FromInt32(16)))
	}
	return (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fconstants.Fcount - int32(1)
}

// C documentation
//
//	// Initializes [compiler].
func initCompiler(tls *libc.TLS, compiler uintptr, parser uintptr, parent uintptr, isMethod uint8) {
	(*Compiler)(unsafe.Pointer(compiler)).Fparser = parser
	(*Compiler)(unsafe.Pointer(compiler)).Fparent = parent
	(*Compiler)(unsafe.Pointer(compiler)).Floop = libc.UintptrFromInt32(0)
	(*Compiler)(unsafe.Pointer(compiler)).FenclosingClass = libc.UintptrFromInt32(0)
	(*Compiler)(unsafe.Pointer(compiler)).FisInitializer = uint8(false1)
	// Initialize these to NULL before allocating in case a GC gets triggered in
	// the middle of initializing the compiler.
	(*Compiler)(unsafe.Pointer(compiler)).Ffn = libc.UintptrFromInt32(0)
	(*Compiler)(unsafe.Pointer(compiler)).Fconstants = libc.UintptrFromInt32(0)
	(*Compiler)(unsafe.Pointer(compiler)).Fattributes = libc.UintptrFromInt32(0)
	(*WrenVM)(unsafe.Pointer((*Parser)(unsafe.Pointer(parser)).Fvm)).Fcompiler = compiler
	// Declare a local slot for either the closure or method receiver so that we
	// don't try to reuse that slot for a user-defined local variable. For
	// methods, we name it "this", so that we can resolve references to that like
	// a normal variable. For functions, they have no explicit "this", so we use
	// an empty name. That way references to "this" inside a function walks up
	// the parent chain to find a method enclosing the function whose "this" we
	// can close over.
	(*Compiler)(unsafe.Pointer(compiler)).FnumLocals = int32(1)
	(*Compiler)(unsafe.Pointer(compiler)).FnumSlots = (*Compiler)(unsafe.Pointer(compiler)).FnumLocals
	if isMethod != 0 {
		(*(*Local)(unsafe.Pointer(compiler + 16))).Fname = __ccgo_ts + 195
		(*(*Local)(unsafe.Pointer(compiler + 16))).Flength = int32(4)
	} else {
		(*(*Local)(unsafe.Pointer(compiler + 16))).Fname = libc.UintptrFromInt32(0)
		(*(*Local)(unsafe.Pointer(compiler + 16))).Flength = 0
	}
	(*(*Local)(unsafe.Pointer(compiler + 16))).Fdepth = -int32(1)
	(*(*Local)(unsafe.Pointer(compiler + 16))).FisUpvalue = uint8(false1)
	if parent == libc.UintptrFromInt32(0) {
		// Compiling top-level code, so the initial scope is module-level.
		(*Compiler)(unsafe.Pointer(compiler)).FscopeDepth = -int32(1)
	} else {
		// The initial scope for functions and methods is local scope.
		(*Compiler)(unsafe.Pointer(compiler)).FscopeDepth = 0
	}
	(*Compiler)(unsafe.Pointer(compiler)).FnumAttributes = 0
	(*Compiler)(unsafe.Pointer(compiler)).Fattributes = XwrenNewMap(tls, (*Parser)(unsafe.Pointer(parser)).Fvm)
	(*Compiler)(unsafe.Pointer(compiler)).Ffn = XwrenNewFunction(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, (*Parser)(unsafe.Pointer(parser)).Fmodule, (*Compiler)(unsafe.Pointer(compiler)).FnumLocals)
}

// Lexing ----------------------------------------------------------------------

type Keyword = struct {
	Fidentifier uintptr
	Flength     size_t
	FtokenType  TokenType
}

// C documentation
//
//	// The table of reserved words and their associated token types.
var keywords = [22]Keyword{
	0: {
		Fidentifier: __ccgo_ts + 200,
		Flength:     uint64(5),
		FtokenType:  int32(TOKEN_BREAK),
	},
	1: {
		Fidentifier: __ccgo_ts + 206,
		Flength:     uint64(8),
		FtokenType:  int32(TOKEN_CONTINUE),
	},
	2: {
		Fidentifier: __ccgo_ts + 215,
		Flength:     uint64(5),
		FtokenType:  int32(TOKEN_CLASS),
	},
	3: {
		Fidentifier: __ccgo_ts + 221,
		Flength:     uint64(9),
		FtokenType:  int32(TOKEN_CONSTRUCT),
	},
	4: {
		Fidentifier: __ccgo_ts + 231,
		Flength:     uint64(4),
		FtokenType:  int32(TOKEN_ELSE),
	},
	5: {
		Fidentifier: __ccgo_ts + 236,
		Flength:     uint64(5),
		FtokenType:  int32(TOKEN_FALSE),
	},
	6: {
		Fidentifier: __ccgo_ts + 242,
		Flength:     uint64(3),
		FtokenType:  int32(TOKEN_FOR),
	},
	7: {
		Fidentifier: __ccgo_ts + 246,
		Flength:     uint64(7),
		FtokenType:  int32(TOKEN_FOREIGN),
	},
	8: {
		Fidentifier: __ccgo_ts + 254,
		Flength:     uint64(2),
		FtokenType:  int32(TOKEN_IF),
	},
	9: {
		Fidentifier: __ccgo_ts + 257,
		Flength:     uint64(6),
		FtokenType:  int32(TOKEN_IMPORT),
	},
	10: {
		Fidentifier: __ccgo_ts + 264,
		Flength:     uint64(2),
		FtokenType:  int32(TOKEN_AS),
	},
	11: {
		Fidentifier: __ccgo_ts + 267,
		Flength:     uint64(2),
		FtokenType:  int32(TOKEN_IN),
	},
	12: {
		Fidentifier: __ccgo_ts + 49,
		Flength:     uint64(2),
		FtokenType:  int32(TOKEN_IS),
	},
	13: {
		Fidentifier: __ccgo_ts + 270,
		Flength:     uint64(4),
		FtokenType:  int32(TOKEN_NULL),
	},
	14: {
		Fidentifier: __ccgo_ts + 275,
		Flength:     uint64(6),
		FtokenType:  int32(TOKEN_RETURN),
	},
	15: {
		Fidentifier: __ccgo_ts + 282,
		Flength:     uint64(6),
		FtokenType:  int32(TOKEN_STATIC),
	},
	16: {
		Fidentifier: __ccgo_ts + 289,
		Flength:     uint64(5),
		FtokenType:  int32(TOKEN_SUPER),
	},
	17: {
		Fidentifier: __ccgo_ts + 195,
		Flength:     uint64(4),
		FtokenType:  int32(TOKEN_THIS),
	},
	18: {
		Fidentifier: __ccgo_ts + 295,
		Flength:     uint64(4),
		FtokenType:  int32(TOKEN_TRUE),
	},
	19: {
		Fidentifier: __ccgo_ts + 300,
		Flength:     uint64(3),
		FtokenType:  int32(TOKEN_VAR),
	},
	20: {
		Fidentifier: __ccgo_ts + 304,
		Flength:     uint64(5),
		FtokenType:  int32(TOKEN_WHILE),
	},
	21: {
		FtokenType: int32(TOKEN_EOF),
	},
}

// C documentation
//
//	// Returns true if [c] is a valid (non-initial) identifier character.
func isName(tls *libc.TLS, c uint8) (r uint8) {
	return libc.BoolUint8(libc.Int32FromUint8(c) >= int32('a') && libc.Int32FromUint8(c) <= int32('z') || libc.Int32FromUint8(c) >= int32('A') && libc.Int32FromUint8(c) <= int32('Z') || libc.Int32FromUint8(c) == int32('_'))
}

// C documentation
//
//	// Returns true if [c] is a digit.
func isDigit(tls *libc.TLS, c uint8) (r uint8) {
	return libc.BoolUint8(libc.Int32FromUint8(c) >= int32('0') && libc.Int32FromUint8(c) <= int32('9'))
}

// C documentation
//
//	// Returns the current character the parser is sitting on.
func peekChar(tls *libc.TLS, parser uintptr) (r uint8) {
	return *(*uint8)(unsafe.Pointer((*Parser)(unsafe.Pointer(parser)).FcurrentChar))
}

// C documentation
//
//	// Returns the character after the current character.
func peekNextChar(tls *libc.TLS, parser uintptr) (r uint8) {
	// If we're at the end of the source, don't read past it.
	if libc.Int32FromUint8(peekChar(tls, parser)) == int32('\000') {
		return uint8('\000')
	}
	return *(*uint8)(unsafe.Pointer((*Parser)(unsafe.Pointer(parser)).FcurrentChar + libc.UintptrFromInt32(1)))
}

// C documentation
//
//	// Advances the parser forward one character.
func nextChar(tls *libc.TLS, parser uintptr) (r uint8) {
	var c uint8
	_ = c
	c = peekChar(tls, parser)
	(*Parser)(unsafe.Pointer(parser)).FcurrentChar++
	if libc.Int32FromUint8(c) == int32('\n') {
		(*Parser)(unsafe.Pointer(parser)).FcurrentLine++
	}
	return c
}

// C documentation
//
//	// If the current character is [c], consumes it and returns `true`.
func matchChar(tls *libc.TLS, parser uintptr, c uint8) (r uint8) {
	if libc.Int32FromUint8(peekChar(tls, parser)) != libc.Int32FromUint8(c) {
		return uint8(false1)
	}
	nextChar(tls, parser)
	return uint8(true1)
}

// C documentation
//
//	// Sets the parser's current token to the given [type] and current character
//	// range.
func makeToken(tls *libc.TLS, parser uintptr, type1 TokenType) {
	(*Parser)(unsafe.Pointer(parser)).Fnext.Ftype1 = type1
	(*Parser)(unsafe.Pointer(parser)).Fnext.Fstart = (*Parser)(unsafe.Pointer(parser)).FtokenStart
	(*Parser)(unsafe.Pointer(parser)).Fnext.Flength = int32(int64((*Parser)(unsafe.Pointer(parser)).FcurrentChar) - int64((*Parser)(unsafe.Pointer(parser)).FtokenStart))
	(*Parser)(unsafe.Pointer(parser)).Fnext.Fline = (*Parser)(unsafe.Pointer(parser)).FcurrentLine
	// Make line tokens appear on the line containing the "\n".
	if type1 == int32(TOKEN_LINE) {
		(*Parser)(unsafe.Pointer(parser)).Fnext.Fline--
	}
}

// C documentation
//
//	// If the current character is [c], then consumes it and makes a token of type
//	// [two]. Otherwise makes a token of type [one].
func twoCharToken(tls *libc.TLS, parser uintptr, c uint8, two TokenType, one TokenType) {
	var v1 int32
	_ = v1
	if matchChar(tls, parser, c) != 0 {
		v1 = two
	} else {
		v1 = one
	}
	makeToken(tls, parser, v1)
}

// C documentation
//
//	// Skips the rest of the current line.
func skipLineComment(tls *libc.TLS, parser uintptr) {
	for libc.Int32FromUint8(peekChar(tls, parser)) != int32('\n') && libc.Int32FromUint8(peekChar(tls, parser)) != int32('\000') {
		nextChar(tls, parser)
	}
}

// C documentation
//
//	// Skips the rest of a block comment.
func skipBlockComment(tls *libc.TLS, parser uintptr) {
	var nesting int32
	_ = nesting
	nesting = int32(1)
	for nesting > 0 {
		if libc.Int32FromUint8(peekChar(tls, parser)) == int32('\000') {
			lexError(tls, parser, __ccgo_ts+310, 0)
			return
		}
		if libc.Int32FromUint8(peekChar(tls, parser)) == int32('/') && libc.Int32FromUint8(peekNextChar(tls, parser)) == int32('*') {
			nextChar(tls, parser)
			nextChar(tls, parser)
			nesting++
			continue
		}
		if libc.Int32FromUint8(peekChar(tls, parser)) == int32('*') && libc.Int32FromUint8(peekNextChar(tls, parser)) == int32('/') {
			nextChar(tls, parser)
			nextChar(tls, parser)
			nesting--
			continue
		}
		// Regular comment character.
		nextChar(tls, parser)
	}
}

// C documentation
//
//	// Reads the next character, which should be a hex digit (0-9, a-f, or A-F) and
//	// returns its numeric value. If the character isn't a hex digit, returns -1.
func readHexDigit(tls *libc.TLS, parser uintptr) (r int32) {
	var c uint8
	_ = c
	c = nextChar(tls, parser)
	if libc.Int32FromUint8(c) >= int32('0') && libc.Int32FromUint8(c) <= int32('9') {
		return libc.Int32FromUint8(c) - int32('0')
	}
	if libc.Int32FromUint8(c) >= int32('a') && libc.Int32FromUint8(c) <= int32('f') {
		return libc.Int32FromUint8(c) - int32('a') + int32(10)
	}
	if libc.Int32FromUint8(c) >= int32('A') && libc.Int32FromUint8(c) <= int32('F') {
		return libc.Int32FromUint8(c) - int32('A') + int32(10)
	}
	// Don't consume it if it isn't expected. Keeps us from reading past the end
	// of an unterminated string.
	(*Parser)(unsafe.Pointer(parser)).FcurrentChar--
	return -int32(1)
}

// C documentation
//
//	// Parses the numeric value of the current token.
func makeNumber(tls *libc.TLS, parser uintptr, isHex uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*int32)(unsafe.Pointer(libc.X__errno_location(tls))) = 0
	if isHex != 0 {
		(*Parser)(unsafe.Pointer(parser)).Fnext.Fvalue = wrenNumToValue(tls, float64(libc.Xstrtoll(tls, (*Parser)(unsafe.Pointer(parser)).FtokenStart, libc.UintptrFromInt32(0), int32(16))))
	} else {
		(*Parser)(unsafe.Pointer(parser)).Fnext.Fvalue = wrenNumToValue(tls, libc.Xstrtod(tls, (*Parser)(unsafe.Pointer(parser)).FtokenStart, libc.UintptrFromInt32(0)))
	}
	if *(*int32)(unsafe.Pointer(libc.X__errno_location(tls))) == int32(ERANGE) {
		lexError(tls, parser, __ccgo_ts+338, libc.VaList(bp+8, uint64(8)))
		(*Parser)(unsafe.Pointer(parser)).Fnext.Fvalue = wrenNumToValue(tls, libc.Float64FromInt32(0))
	}
	// We don't check that the entire token is consumed after calling strtoll()
	// or strtod() because we've already scanned it ourselves and know it's valid.
	makeToken(tls, parser, int32(TOKEN_NUMBER))
}

// C documentation
//
//	// Finishes lexing a hexadecimal number literal.
func readHexNumber(tls *libc.TLS, parser uintptr) {
	// Skip past the `x` used to denote a hexadecimal literal.
	nextChar(tls, parser)
	// Iterate over all the valid hexadecimal digits found.
	for readHexDigit(tls, parser) != -int32(1) {
		continue
	}
	makeNumber(tls, parser, uint8(true1))
}

// C documentation
//
//	// Finishes lexing a number literal.
func readNumber(tls *libc.TLS, parser uintptr) {
	for isDigit(tls, peekChar(tls, parser)) != 0 {
		nextChar(tls, parser)
	}
	// See if it has a floating point. Make sure there is a digit after the "."
	// so we don't get confused by method calls on number literals.
	if libc.Int32FromUint8(peekChar(tls, parser)) == int32('.') && isDigit(tls, peekNextChar(tls, parser)) != 0 {
		nextChar(tls, parser)
		for isDigit(tls, peekChar(tls, parser)) != 0 {
			nextChar(tls, parser)
		}
	}
	// See if the number is in scientific notation.
	if matchChar(tls, parser, uint8('e')) != 0 || matchChar(tls, parser, uint8('E')) != 0 {
		// Allow a single positive/negative exponent symbol.
		if !(matchChar(tls, parser, uint8('+')) != 0) {
			matchChar(tls, parser, uint8('-'))
		}
		if !(isDigit(tls, peekChar(tls, parser)) != 0) {
			lexError(tls, parser, __ccgo_ts+373, 0)
		}
		for isDigit(tls, peekChar(tls, parser)) != 0 {
			nextChar(tls, parser)
		}
	}
	makeNumber(tls, parser, uint8(false1))
}

// C documentation
//
//	// Finishes lexing an identifier. Handles reserved words.
func readName(tls *libc.TLS, parser uintptr, type1 TokenType, firstChar uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var c uint8
	var i int32
	var length size_t
	var _ /* string at bp+0 */ ByteBuffer
	_, _, _ = c, i, length
	XwrenByteBufferInit(tls, bp)
	XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, firstChar)
	for isName(tls, peekChar(tls, parser)) != 0 || isDigit(tls, peekChar(tls, parser)) != 0 {
		c = nextChar(tls, parser)
		XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, c)
	}
	// Update the type if it's a keyword.
	length = libc.Uint64FromInt64(int64((*Parser)(unsafe.Pointer(parser)).FcurrentChar) - int64((*Parser)(unsafe.Pointer(parser)).FtokenStart))
	i = 0
	for {
		if !(keywords[i].Fidentifier != libc.UintptrFromInt32(0)) {
			break
		}
		if length == keywords[i].Flength && libc.Xmemcmp(tls, (*Parser)(unsafe.Pointer(parser)).FtokenStart, keywords[i].Fidentifier, length) == 0 {
			type1 = keywords[i].FtokenType
			break
		}
		goto _1
	_1:
		;
		i++
	}
	(*Parser)(unsafe.Pointer(parser)).Fnext.Fvalue = XwrenNewStringLength(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, (*(*ByteBuffer)(unsafe.Pointer(bp))).Fdata, libc.Uint64FromInt32((*(*ByteBuffer)(unsafe.Pointer(bp))).Fcount))
	XwrenByteBufferClear(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp)
	makeToken(tls, parser, type1)
}

// C documentation
//
//	// Reads [digits] hex digits in a string literal and returns their number value.
func readHexEscape(tls *libc.TLS, parser uintptr, digits int32, description uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var digit, i, value int32
	_, _, _ = digit, i, value
	value = 0
	i = 0
	for {
		if !(i < digits) {
			break
		}
		if libc.Int32FromUint8(peekChar(tls, parser)) == int32('"') || libc.Int32FromUint8(peekChar(tls, parser)) == int32('\000') {
			lexError(tls, parser, __ccgo_ts+407, libc.VaList(bp+8, description))
			// Don't consume it if it isn't expected. Keeps us from reading past the
			// end of an unterminated string.
			(*Parser)(unsafe.Pointer(parser)).FcurrentChar--
			break
		}
		digit = readHexDigit(tls, parser)
		if digit == -int32(1) {
			lexError(tls, parser, __ccgo_ts+438, libc.VaList(bp+8, description))
			break
		}
		value = value*int32(16) | digit
		goto _1
	_1:
		;
		i++
	}
	return value
}

// C documentation
//
//	// Reads a hex digit Unicode escape sequence in a string literal.
func readUnicodeEscape(tls *libc.TLS, parser uintptr, string1 uintptr, length int32) {
	var numBytes, value int32
	_, _ = numBytes, value
	value = readHexEscape(tls, parser, length, __ccgo_ts+466)
	// Grow the buffer enough for the encoded result.
	numBytes = XwrenUtf8EncodeNumBytes(tls, value)
	if numBytes != 0 {
		XwrenByteBufferFill(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, string1, uint8(0), numBytes)
		XwrenUtf8Encode(tls, value, (*ByteBuffer)(unsafe.Pointer(string1)).Fdata+uintptr((*ByteBuffer)(unsafe.Pointer(string1)).Fcount)-uintptr(numBytes))
	}
}

func readRawString(tls *libc.TLS, parser uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var c, c1, c2, isWhitespace, skippable uint8
	var count, firstNewline, lastNewline, offset, skipEnd, skipStart, v2, v3, v4, v5 int32
	var type1 TokenType
	var _ /* string at bp+0 */ ByteBuffer
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, c1, c2, count, firstNewline, isWhitespace, lastNewline, offset, skipEnd, skipStart, skippable, type1, v2, v3, v4, v5
	XwrenByteBufferInit(tls, bp)
	type1 = int32(TOKEN_STRING)
	//consume the second and third "
	nextChar(tls, parser)
	nextChar(tls, parser)
	skipStart = 0
	firstNewline = -int32(1)
	skipEnd = -int32(1)
	lastNewline = -int32(1)
	for {
		c = nextChar(tls, parser)
		c1 = peekChar(tls, parser)
		c2 = peekNextChar(tls, parser)
		if libc.Int32FromUint8(c) == int32('\r') {
			goto _1
		}
		if libc.Int32FromUint8(c) == int32('\n') {
			lastNewline = (*(*ByteBuffer)(unsafe.Pointer(bp))).Fcount
			skipEnd = lastNewline
			if firstNewline == -int32(1) {
				v2 = (*(*ByteBuffer)(unsafe.Pointer(bp))).Fcount
			} else {
				v2 = firstNewline
			}
			firstNewline = v2
		}
		if libc.Int32FromUint8(c) == int32('"') && libc.Int32FromUint8(c1) == int32('"') && libc.Int32FromUint8(c2) == int32('"') {
			break
		}
		isWhitespace = libc.BoolUint8(libc.Int32FromUint8(c) == int32(' ') || libc.Int32FromUint8(c) == int32('\t'))
		if libc.Int32FromUint8(c) == int32('\n') || isWhitespace != 0 {
			v3 = skipEnd
		} else {
			v3 = -int32(1)
		}
		skipEnd = v3
		// If we haven't seen a newline or other character yet,
		// and still seeing whitespace, count the characters
		// as skippable till we know otherwise
		skippable = libc.BoolUint8(skipStart != -int32(1) && isWhitespace != 0 && firstNewline == -int32(1))
		if skippable != 0 {
			v4 = (*(*ByteBuffer)(unsafe.Pointer(bp))).Fcount + int32(1)
		} else {
			v4 = skipStart
		}
		skipStart = v4
		// We've counted leading whitespace till we hit something else,
		// but it's not a newline, so we reset skipStart since we need these characters
		if firstNewline == -int32(1) && !(isWhitespace != 0) && libc.Int32FromUint8(c) != int32('\n') {
			skipStart = -int32(1)
		}
		if libc.Int32FromUint8(c) == int32('\000') || libc.Int32FromUint8(c1) == int32('\000') || libc.Int32FromUint8(c2) == int32('\000') {
			lexError(tls, parser, __ccgo_ts+474, 0)
			// Don't consume it if it isn't expected. Keeps us from reading past the
			// end of an unterminated string.
			(*Parser)(unsafe.Pointer(parser)).FcurrentChar--
			break
		}
		XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, c)
		goto _1
	_1:
	}
	//consume the second and third "
	nextChar(tls, parser)
	nextChar(tls, parser)
	offset = 0
	count = (*(*ByteBuffer)(unsafe.Pointer(bp))).Fcount
	if firstNewline != -int32(1) && skipStart == firstNewline {
		offset = firstNewline + int32(1)
	}
	if lastNewline != -int32(1) && skipEnd == lastNewline {
		count = lastNewline
	}
	if offset > count {
		v5 = count
	} else {
		v5 = offset
	}
	count -= v5
	(*Parser)(unsafe.Pointer(parser)).Fnext.Fvalue = XwrenNewStringLength(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, (*(*ByteBuffer)(unsafe.Pointer(bp))).Fdata+uintptr(offset), libc.Uint64FromInt32(count))
	XwrenByteBufferClear(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp)
	makeToken(tls, parser, type1)
}

// C documentation
//
//	// Finishes lexing a string literal.
func readString(tls *libc.TLS, parser uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var c uint8
	var type1 TokenType
	var v2 int32
	var v3 uintptr
	var _ /* string at bp+0 */ ByteBuffer
	_, _, _, _ = c, type1, v2, v3
	type1 = int32(TOKEN_STRING)
	XwrenByteBufferInit(tls, bp)
	for {
		c = nextChar(tls, parser)
		if libc.Int32FromUint8(c) == int32('"') {
			break
		}
		if libc.Int32FromUint8(c) == int32('\r') {
			goto _1
		}
		if libc.Int32FromUint8(c) == int32('\000') {
			lexError(tls, parser, __ccgo_ts+499, 0)
			// Don't consume it if it isn't expected. Keeps us from reading past the
			// end of an unterminated string.
			(*Parser)(unsafe.Pointer(parser)).FcurrentChar--
			break
		}
		if libc.Int32FromUint8(c) == int32('%') {
			if (*Parser)(unsafe.Pointer(parser)).FnumParens < int32(MAX_INTERPOLATION_NESTING) {
				// TODO: Allow format string.
				if libc.Int32FromUint8(nextChar(tls, parser)) != int32('(') {
					lexError(tls, parser, __ccgo_ts+520, 0)
				}
				v3 = parser + 176
				v2 = *(*int32)(unsafe.Pointer(v3))
				*(*int32)(unsafe.Pointer(v3))++
				*(*int32)(unsafe.Pointer(parser + 144 + uintptr(v2)*4)) = int32(1)
				type1 = int32(TOKEN_INTERPOLATION)
				break
			}
			lexError(tls, parser, __ccgo_ts+543, libc.VaList(bp+24, int32(MAX_INTERPOLATION_NESTING)))
		}
		if libc.Int32FromUint8(c) == int32('\\') {
			switch libc.Int32FromUint8(nextChar(tls, parser)) {
			case int32('"'):
				XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, uint8('"'))
			case int32('\\'):
				XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, uint8('\\'))
			case int32('%'):
				XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, uint8('%'))
			case int32('0'):
				XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, uint8('\000'))
			case int32('a'):
				XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, uint8('\a'))
			case int32('b'):
				XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, uint8('\b'))
			case int32('e'):
				XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, uint8('\033'))
			case int32('f'):
				XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, uint8('\f'))
			case int32('n'):
				XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, uint8('\n'))
			case int32('r'):
				XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, uint8('\r'))
			case int32('t'):
				XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, uint8('\t'))
			case int32('u'):
				readUnicodeEscape(tls, parser, bp, int32(4))
			case int32('U'):
				readUnicodeEscape(tls, parser, bp, int32(8))
			case int32('v'):
				XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, uint8('\v'))
			case int32('x'):
				XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, libc.Uint8FromInt32(readHexEscape(tls, parser, int32(2), __ccgo_ts+587)))
			default:
				lexError(tls, parser, __ccgo_ts+592, libc.VaList(bp+24, libc.Int32FromUint8(*(*uint8)(unsafe.Pointer((*Parser)(unsafe.Pointer(parser)).FcurrentChar - libc.UintptrFromInt32(1))))))
				break
			}
		} else {
			XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp, c)
		}
		goto _1
	_1:
	}
	(*Parser)(unsafe.Pointer(parser)).Fnext.Fvalue = XwrenNewStringLength(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, (*(*ByteBuffer)(unsafe.Pointer(bp))).Fdata, libc.Uint64FromInt32((*(*ByteBuffer)(unsafe.Pointer(bp))).Fcount))
	XwrenByteBufferClear(tls, (*Parser)(unsafe.Pointer(parser)).Fvm, bp)
	makeToken(tls, parser, type1)
}

// C documentation
//
//	// Lex the next token and store it in [parser.next].
func nextToken(tls *libc.TLS, parser uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var c uint8
	var v34, v39 int32
	var v35 uintptr
	var v36 bool
	_, _, _, _, _ = c, v34, v35, v36, v39
	(*Parser)(unsafe.Pointer(parser)).Fprevious = (*Parser)(unsafe.Pointer(parser)).Fcurrent
	(*Parser)(unsafe.Pointer(parser)).Fcurrent = (*Parser)(unsafe.Pointer(parser)).Fnext
	// If we are out of tokens, don't try to tokenize any more. We *do* still
	// copy the TOKEN_EOF to previous so that code that expects it to be consumed
	// will still work.
	if (*Parser)(unsafe.Pointer(parser)).Fnext.Ftype1 == int32(TOKEN_EOF) {
		return
	}
	if (*Parser)(unsafe.Pointer(parser)).Fcurrent.Ftype1 == int32(TOKEN_EOF) {
		return
	}
	for libc.Int32FromUint8(peekChar(tls, parser)) != int32('\000') {
		(*Parser)(unsafe.Pointer(parser)).FtokenStart = (*Parser)(unsafe.Pointer(parser)).FcurrentChar
		c = nextChar(tls, parser)
		switch libc.Int32FromUint8(c) {
		case int32('('):
			goto _1
		case int32(')'):
			goto _2
		case int32('['):
			goto _3
		case int32(']'):
			goto _4
		case int32('{'):
			goto _5
		case int32('}'):
			goto _6
		case int32(':'):
			goto _7
		case int32(','):
			goto _8
		case int32('*'):
			goto _9
		case int32('%'):
			goto _10
		case int32('#'):
			goto _11
		case int32('^'):
			goto _12
		case int32('+'):
			goto _13
		case int32('-'):
			goto _14
		case int32('~'):
			goto _15
		case int32('?'):
			goto _16
		case int32('|'):
			goto _17
		case int32('&'):
			goto _18
		case int32('='):
			goto _19
		case int32('!'):
			goto _20
		case int32('.'):
			goto _21
		case int32('/'):
			goto _22
		case int32('<'):
			goto _23
		case int32('>'):
			goto _24
		case int32('\n'):
			goto _25
		case int32('\t'):
			goto _26
		case int32('\r'):
			goto _27
		case int32(' '):
			goto _28
		case int32('"'):
			goto _29
		case int32('_'):
			goto _30
		case int32('0'):
			goto _31
		default:
			goto _32
		}
		goto _33
	_1:
		;
		// If we are inside an interpolated expression, count the unmatched "(".
		if (*Parser)(unsafe.Pointer(parser)).FnumParens > 0 {
			*(*int32)(unsafe.Pointer(parser + 144 + uintptr((*Parser)(unsafe.Pointer(parser)).FnumParens-int32(1))*4))++
		}
		makeToken(tls, parser, int32(TOKEN_LEFT_PAREN))
		return
	_2:
		;
		// If we are inside an interpolated expression, count the ")".
		if v36 = (*Parser)(unsafe.Pointer(parser)).FnumParens > 0; v36 {
			v35 = parser + 144 + uintptr((*Parser)(unsafe.Pointer(parser)).FnumParens-int32(1))*4
			*(*int32)(unsafe.Pointer(v35))--
			v34 = *(*int32)(unsafe.Pointer(v35))
		}
		if v36 && v34 == 0 {
			// This is the final ")", so the interpolation expression has ended.
			// This ")" now begins the next section of the template string.
			(*Parser)(unsafe.Pointer(parser)).FnumParens--
			readString(tls, parser)
			return
		}
		makeToken(tls, parser, int32(TOKEN_RIGHT_PAREN))
		return
	_3:
		;
		makeToken(tls, parser, int32(TOKEN_LEFT_BRACKET))
		return
	_4:
		;
		makeToken(tls, parser, int32(TOKEN_RIGHT_BRACKET))
		return
	_5:
		;
		makeToken(tls, parser, int32(TOKEN_LEFT_BRACE))
		return
	_6:
		;
		makeToken(tls, parser, int32(TOKEN_RIGHT_BRACE))
		return
	_7:
		;
		makeToken(tls, parser, int32(TOKEN_COLON))
		return
	_8:
		;
		makeToken(tls, parser, int32(TOKEN_COMMA))
		return
	_9:
		;
		makeToken(tls, parser, int32(TOKEN_STAR))
		return
	_10:
		;
		makeToken(tls, parser, int32(TOKEN_PERCENT))
		return
	_11:
		;
		// Ignore shebang on the first line.
		if (*Parser)(unsafe.Pointer(parser)).FcurrentLine == int32(1) && libc.Int32FromUint8(peekChar(tls, parser)) == int32('!') && libc.Int32FromUint8(peekNextChar(tls, parser)) == int32('/') {
			skipLineComment(tls, parser)
			goto _33
		}
		// Otherwise we treat it as a token
		makeToken(tls, parser, int32(TOKEN_HASH))
		return
	_12:
		;
		makeToken(tls, parser, int32(TOKEN_CARET))
		return
	_13:
		;
		makeToken(tls, parser, int32(TOKEN_PLUS))
		return
	_14:
		;
		makeToken(tls, parser, int32(TOKEN_MINUS))
		return
	_15:
		;
		makeToken(tls, parser, int32(TOKEN_TILDE))
		return
	_16:
		;
		makeToken(tls, parser, int32(TOKEN_QUESTION))
		return
	_17:
		;
		twoCharToken(tls, parser, uint8('|'), int32(TOKEN_PIPEPIPE), int32(TOKEN_PIPE))
		return
	_18:
		;
		twoCharToken(tls, parser, uint8('&'), int32(TOKEN_AMPAMP), int32(TOKEN_AMP))
		return
	_19:
		;
		twoCharToken(tls, parser, uint8('='), int32(TOKEN_EQEQ), int32(TOKEN_EQ))
		return
	_20:
		;
		twoCharToken(tls, parser, uint8('='), int32(TOKEN_BANGEQ), int32(TOKEN_BANG))
		return
	_21:
		;
		if matchChar(tls, parser, uint8('.')) != 0 {
			twoCharToken(tls, parser, uint8('.'), int32(TOKEN_DOTDOTDOT), int32(TOKEN_DOTDOT))
			return
		}
		makeToken(tls, parser, int32(TOKEN_DOT))
		return
	_22:
		;
		if matchChar(tls, parser, uint8('/')) != 0 {
			skipLineComment(tls, parser)
			goto _33
		}
		if matchChar(tls, parser, uint8('*')) != 0 {
			skipBlockComment(tls, parser)
			goto _33
		}
		makeToken(tls, parser, int32(TOKEN_SLASH))
		return
	_23:
		;
		if matchChar(tls, parser, uint8('<')) != 0 {
			makeToken(tls, parser, int32(TOKEN_LTLT))
		} else {
			twoCharToken(tls, parser, uint8('='), int32(TOKEN_LTEQ), int32(TOKEN_LT))
		}
		return
	_24:
		;
		if matchChar(tls, parser, uint8('>')) != 0 {
			makeToken(tls, parser, int32(TOKEN_GTGT))
		} else {
			twoCharToken(tls, parser, uint8('='), int32(TOKEN_GTEQ), int32(TOKEN_GT))
		}
		return
	_25:
		;
		makeToken(tls, parser, int32(TOKEN_LINE))
		return
	_28:
		;
	_27:
		;
	_26:
		;
		// Skip forward until we run out of whitespace.
	_38:
		;
		if !(libc.Int32FromUint8(peekChar(tls, parser)) == int32(' ') || libc.Int32FromUint8(peekChar(tls, parser)) == int32('\r') || libc.Int32FromUint8(peekChar(tls, parser)) == int32('\t')) {
			goto _37
		}
		nextChar(tls, parser)
		goto _38
	_37:
		;
		goto _33
	_29:
		;
		if libc.Int32FromUint8(peekChar(tls, parser)) == int32('"') && libc.Int32FromUint8(peekNextChar(tls, parser)) == int32('"') {
			readRawString(tls, parser)
			return
		}
		readString(tls, parser)
		return
	_30:
		;
		if libc.Int32FromUint8(peekChar(tls, parser)) == int32('_') {
			v39 = int32(TOKEN_STATIC_FIELD)
		} else {
			v39 = int32(TOKEN_FIELD)
		}
		readName(tls, parser, v39, c)
		return
	_31:
		;
		if libc.Int32FromUint8(peekChar(tls, parser)) == int32('x') {
			readHexNumber(tls, parser)
			return
		}
		readNumber(tls, parser)
		return
	_32:
		;
		if isName(tls, c) != 0 {
			readName(tls, parser, int32(TOKEN_NAME), c)
		} else {
			if isDigit(tls, c) != 0 {
				readNumber(tls, parser)
			} else {
				if libc.Int32FromUint8(c) >= int32(32) && libc.Int32FromUint8(c) <= int32(126) {
					lexError(tls, parser, __ccgo_ts+623, libc.VaList(bp+8, libc.Int32FromUint8(c)))
				} else {
					// Don't show non-ASCII values since we didn't UTF-8 decode the
					// bytes. Since there are no non-ASCII byte values that are
					// meaningful code units in Wren, the lexer works on raw bytes,
					// even though the source code and console output are UTF-8.
					lexError(tls, parser, __ccgo_ts+647, libc.VaList(bp+8, libc.Int32FromUint8(c)))
				}
				(*Parser)(unsafe.Pointer(parser)).Fnext.Ftype1 = int32(TOKEN_ERROR)
				(*Parser)(unsafe.Pointer(parser)).Fnext.Flength = 0
			}
		}
		return
	_33:
	}
	// If we get here, we're out of source, so just make EOF tokens.
	(*Parser)(unsafe.Pointer(parser)).FtokenStart = (*Parser)(unsafe.Pointer(parser)).FcurrentChar
	makeToken(tls, parser, int32(TOKEN_EOF))
}

// Parsing ---------------------------------------------------------------------

// C documentation
//
//	// Returns the type of the current token.
func peek(tls *libc.TLS, compiler uintptr) (r TokenType) {
	return (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fcurrent.Ftype1
}

// C documentation
//
//	// Returns the type of the current token.
func peekNext(tls *libc.TLS, compiler uintptr) (r TokenType) {
	return (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fnext.Ftype1
}

// C documentation
//
//	// Consumes the current token if its type is [expected]. Returns true if a
//	// token was consumed.
func match(tls *libc.TLS, compiler uintptr, expected TokenType) (r uint8) {
	if peek(tls, compiler) != expected {
		return uint8(false1)
	}
	nextToken(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparser)
	return uint8(true1)
}

// C documentation
//
//	// Consumes the current token. Emits an error if its type is not [expected].
func consume(tls *libc.TLS, compiler uintptr, expected TokenType, errorMessage uintptr) {
	nextToken(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparser)
	if (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Ftype1 != expected {
		error1(tls, compiler, errorMessage, 0)
		// If the next token is the one we want, assume the current one is just a
		// spurious error and discard it to minimize the number of cascaded errors.
		if (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fcurrent.Ftype1 == expected {
			nextToken(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparser)
		}
	}
}

// C documentation
//
//	// Matches one or more newlines. Returns true if at least one was found.
func matchLine(tls *libc.TLS, compiler uintptr) (r uint8) {
	if !(match(tls, compiler, int32(TOKEN_LINE)) != 0) {
		return uint8(false1)
	}
	for match(tls, compiler, int32(TOKEN_LINE)) != 0 {
	}
	return uint8(true1)
}

// C documentation
//
//	// Discards any newlines starting at the current token.
func ignoreNewlines(tls *libc.TLS, compiler uintptr) {
	matchLine(tls, compiler)
}

// C documentation
//
//	// Consumes the current token. Emits an error if it is not a newline. Then
//	// discards any duplicate newlines following it.
func consumeLine(tls *libc.TLS, compiler uintptr, errorMessage uintptr) {
	consume(tls, compiler, int32(TOKEN_LINE), errorMessage)
	ignoreNewlines(tls, compiler)
}

func allowLineBeforeDot(tls *libc.TLS, compiler uintptr) {
	if peek(tls, compiler) == int32(TOKEN_LINE) && peekNext(tls, compiler) == int32(TOKEN_DOT) {
		nextToken(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparser)
	}
}

// Variables and scopes --------------------------------------------------------

// C documentation
//
//	// Emits one single-byte argument. Returns its index.
func emitByte(tls *libc.TLS, compiler uintptr, byte1 int32) (r int32) {
	XwrenByteBufferWrite(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, (*Compiler)(unsafe.Pointer(compiler)).Ffn+24, libc.Uint8FromInt32(byte1))
	// Assume the instruction is associated with the most recently consumed token.
	XwrenIntBufferWrite(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fdebug+8, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Fline)
	return (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fcode.Fcount - int32(1)
}

// C documentation
//
//	// Emits one bytecode instruction.
func emitOp(tls *libc.TLS, compiler uintptr, instruction Code) {
	emitByte(tls, compiler, instruction)
	// Keep track of the stack's high water mark.
	*(*int32)(unsafe.Pointer(compiler + 8216)) += stackEffects[instruction]
	if (*Compiler)(unsafe.Pointer(compiler)).FnumSlots > (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).FmaxSlots {
		(*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).FmaxSlots = (*Compiler)(unsafe.Pointer(compiler)).FnumSlots
	}
}

// C documentation
//
//	// Emits one 16-bit argument, which will be written big endian.
func emitShort(tls *libc.TLS, compiler uintptr, arg int32) {
	emitByte(tls, compiler, arg>>int32(8)&int32(0xff))
	emitByte(tls, compiler, arg&int32(0xff))
}

// C documentation
//
//	// Emits one bytecode instruction followed by a 8-bit argument. Returns the
//	// index of the argument in the bytecode.
func emitByteArg(tls *libc.TLS, compiler uintptr, instruction Code, arg int32) (r int32) {
	emitOp(tls, compiler, instruction)
	return emitByte(tls, compiler, arg)
}

// C documentation
//
//	// Emits one bytecode instruction followed by a 16-bit argument, which will be
//	// written big endian.
func emitShortArg(tls *libc.TLS, compiler uintptr, instruction Code, arg int32) {
	emitOp(tls, compiler, instruction)
	emitShort(tls, compiler, arg)
}

// C documentation
//
//	// Emits [instruction] followed by a placeholder for a jump offset. The
//	// placeholder can be patched by calling [jumpPatch]. Returns the index of the
//	// placeholder.
func emitJump(tls *libc.TLS, compiler uintptr, instruction Code) (r int32) {
	emitOp(tls, compiler, instruction)
	emitByte(tls, compiler, int32(0xff))
	return emitByte(tls, compiler, int32(0xff)) - int32(1)
}

// C documentation
//
//	// Creates a new constant for the current value and emits the bytecode to load
//	// it from the constant table.
func emitConstant(tls *libc.TLS, compiler uintptr, value Value) {
	var constant int32
	_ = constant
	constant = addConstant(tls, compiler, value)
	// Compile the code to load the constant.
	emitShortArg(tls, compiler, int32(CODE_CONSTANT), constant)
}

// C documentation
//
//	// Create a new local variable with [name]. Assumes the current scope is local
//	// and the name is unique.
func addLocal(tls *libc.TLS, compiler uintptr, name uintptr, length int32) (r int32) {
	var local, v2 uintptr
	var v1 int32
	_, _, _ = local, v1, v2
	local = compiler + 16 + uintptr((*Compiler)(unsafe.Pointer(compiler)).FnumLocals)*24
	(*Local)(unsafe.Pointer(local)).Fname = name
	(*Local)(unsafe.Pointer(local)).Flength = length
	(*Local)(unsafe.Pointer(local)).Fdepth = (*Compiler)(unsafe.Pointer(compiler)).FscopeDepth
	(*Local)(unsafe.Pointer(local)).FisUpvalue = uint8(false1)
	v2 = compiler + 6160
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2))++
	return v1
}

// C documentation
//
//	// Declares a variable in the current scope whose name is the given token.
//	//
//	// If [token] is `NULL`, uses the previously consumed token. Returns its symbol.
func declareVariable(tls *libc.TLS, compiler uintptr, token uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var i, symbol int32
	var local uintptr
	var _ /* line at bp+0 */ int32
	_, _, _ = i, local, symbol
	if token == libc.UintptrFromInt32(0) {
		token = (*Compiler)(unsafe.Pointer(compiler)).Fparser + 112
	}
	if (*Token)(unsafe.Pointer(token)).Flength > int32(MAX_VARIABLE_NAME) {
		error1(tls, compiler, __ccgo_ts+666, libc.VaList(bp+16, int32(MAX_VARIABLE_NAME)))
	}
	// Top-level module scope.
	if (*Compiler)(unsafe.Pointer(compiler)).FscopeDepth == -int32(1) {
		*(*int32)(unsafe.Pointer(bp)) = -int32(1)
		symbol = XwrenDefineVariable(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fmodule, (*Token)(unsafe.Pointer(token)).Fstart, libc.Uint64FromInt32((*Token)(unsafe.Pointer(token)).Flength), libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)), bp)
		if symbol == -int32(1) {
			error1(tls, compiler, __ccgo_ts+717, 0)
		} else {
			if symbol == -int32(2) {
				error1(tls, compiler, __ccgo_ts+753, 0)
			} else {
				if symbol == -int32(3) {
					error1(tls, compiler, __ccgo_ts+788, libc.VaList(bp+16, (*Token)(unsafe.Pointer(token)).Flength, (*Token)(unsafe.Pointer(token)).Fstart, *(*int32)(unsafe.Pointer(bp))))
				}
			}
		}
		return symbol
	}
	// See if there is already a variable with this name declared in the current
	// scope. (Outer scopes are OK: those get shadowed.)
	i = (*Compiler)(unsafe.Pointer(compiler)).FnumLocals - int32(1)
	for {
		if !(i >= 0) {
			break
		}
		local = compiler + 16 + uintptr(i)*24
		// Once we escape this scope and hit an outer one, we can stop.
		if (*Local)(unsafe.Pointer(local)).Fdepth < (*Compiler)(unsafe.Pointer(compiler)).FscopeDepth {
			break
		}
		if (*Local)(unsafe.Pointer(local)).Flength == (*Token)(unsafe.Pointer(token)).Flength && libc.Xmemcmp(tls, (*Local)(unsafe.Pointer(local)).Fname, (*Token)(unsafe.Pointer(token)).Fstart, libc.Uint64FromInt32((*Token)(unsafe.Pointer(token)).Flength)) == 0 {
			error1(tls, compiler, __ccgo_ts+862, 0)
			return i
		}
		goto _1
	_1:
		;
		i--
	}
	if (*Compiler)(unsafe.Pointer(compiler)).FnumLocals == int32(MAX_LOCALS) {
		error1(tls, compiler, __ccgo_ts+906, libc.VaList(bp+16, int32(MAX_LOCALS)))
		return -int32(1)
	}
	return addLocal(tls, compiler, (*Token)(unsafe.Pointer(token)).Fstart, (*Token)(unsafe.Pointer(token)).Flength)
}

// C documentation
//
//	// Parses a name token and declares a variable in the current scope with that
//	// name. Returns its slot.
func declareNamedVariable(tls *libc.TLS, compiler uintptr) (r int32) {
	consume(tls, compiler, int32(TOKEN_NAME), __ccgo_ts+958)
	return declareVariable(tls, compiler, libc.UintptrFromInt32(0))
}

// C documentation
//
//	// Stores a variable with the previously defined symbol in the current scope.
func defineVariable(tls *libc.TLS, compiler uintptr, symbol int32) {
	// Store the variable. If it's a local, the result of the initializer is
	// in the correct slot on the stack already so we're done.
	if (*Compiler)(unsafe.Pointer(compiler)).FscopeDepth >= 0 {
		return
	}
	// It's a module-level variable, so store the value in the module slot and
	// then discard the temporary for the initializer.
	emitShortArg(tls, compiler, int32(CODE_STORE_MODULE_VAR), symbol)
	emitOp(tls, compiler, int32(CODE_POP))
}

// C documentation
//
//	// Starts a new local block scope.
func pushScope(tls *libc.TLS, compiler uintptr) {
	(*Compiler)(unsafe.Pointer(compiler)).FscopeDepth++
}

// C documentation
//
//	// Generates code to discard local variables at [depth] or greater. Does *not*
//	// actually undeclare variables or pop any scopes, though. This is called
//	// directly when compiling "break" statements to ditch the local variables
//	// before jumping out of the loop even though they are still in scope *past*
//	// the break instruction.
//	//
//	// Returns the number of local variables that were eliminated.
func discardLocals(tls *libc.TLS, compiler uintptr, depth int32) (r int32) {
	var local int32
	_ = local
	local = (*Compiler)(unsafe.Pointer(compiler)).FnumLocals - int32(1)
	for local >= 0 && (*(*Local)(unsafe.Pointer(compiler + 16 + uintptr(local)*24))).Fdepth >= depth {
		// If the local was closed over, make sure the upvalue gets closed when it
		// goes out of scope on the stack. We use emitByte() and not emitOp() here
		// because we don't want to track that stack effect of these pops since the
		// variables are still in scope after the break.
		if (*(*Local)(unsafe.Pointer(compiler + 16 + uintptr(local)*24))).FisUpvalue != 0 {
			emitByte(tls, compiler, int32(CODE_CLOSE_UPVALUE))
		} else {
			emitByte(tls, compiler, int32(CODE_POP))
		}
		local--
	}
	return (*Compiler)(unsafe.Pointer(compiler)).FnumLocals - local - int32(1)
}

// C documentation
//
//	// Closes the last pushed block scope and discards any local variables declared
//	// in that scope. This should only be called in a statement context where no
//	// temporaries are still on the stack.
func popScope(tls *libc.TLS, compiler uintptr) {
	var popped int32
	_ = popped
	popped = discardLocals(tls, compiler, (*Compiler)(unsafe.Pointer(compiler)).FscopeDepth)
	*(*int32)(unsafe.Pointer(compiler + 6160)) -= popped
	*(*int32)(unsafe.Pointer(compiler + 8216)) -= popped
	(*Compiler)(unsafe.Pointer(compiler)).FscopeDepth--
}

// C documentation
//
//	// Attempts to look up the name in the local variables of [compiler]. If found,
//	// returns its index, otherwise returns -1.
func resolveLocal(tls *libc.TLS, compiler uintptr, name uintptr, length int32) (r int32) {
	var i int32
	_ = i
	// Look it up in the local scopes. Look in reverse order so that the most
	// nested variable is found first and shadows outer ones.
	i = (*Compiler)(unsafe.Pointer(compiler)).FnumLocals - int32(1)
	for {
		if !(i >= 0) {
			break
		}
		if (*(*Local)(unsafe.Pointer(compiler + 16 + uintptr(i)*24))).Flength == length && libc.Xmemcmp(tls, name, (*(*Local)(unsafe.Pointer(compiler + 16 + uintptr(i)*24))).Fname, libc.Uint64FromInt32(length)) == 0 {
			return i
		}
		goto _1
	_1:
		;
		i--
	}
	return -int32(1)
}

// C documentation
//
//	// Adds an upvalue to [compiler]'s function with the given properties. Does not
//	// add one if an upvalue for that variable is already in the list. Returns the
//	// index of the upvalue.
func addUpvalue(tls *libc.TLS, compiler uintptr, isLocal uint8, index int32) (r int32) {
	var i, v2 int32
	var upvalue, v3 uintptr
	_, _, _, _ = i, upvalue, v2, v3
	// Look for an existing one.
	i = 0
	for {
		if !(i < (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).FnumUpvalues) {
			break
		}
		upvalue = compiler + 6164 + uintptr(i)*8
		if (*CompilerUpvalue)(unsafe.Pointer(upvalue)).Findex == index && (*CompilerUpvalue)(unsafe.Pointer(upvalue)).FisLocal == isLocal {
			return i
		}
		goto _1
	_1:
		;
		i++
	}
	// If we got here, it's a new upvalue.
	(*(*CompilerUpvalue)(unsafe.Pointer(compiler + 6164 + uintptr((*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).FnumUpvalues)*8))).FisLocal = isLocal
	(*(*CompilerUpvalue)(unsafe.Pointer(compiler + 6164 + uintptr((*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).FnumUpvalues)*8))).Findex = index
	v3 = (*Compiler)(unsafe.Pointer(compiler)).Ffn + 68
	v2 = *(*int32)(unsafe.Pointer(v3))
	*(*int32)(unsafe.Pointer(v3))++
	return v2
}

// C documentation
//
//	// Attempts to look up [name] in the functions enclosing the one being compiled
//	// by [compiler]. If found, it adds an upvalue for it to this compiler's list
//	// of upvalues (unless it's already in there) and returns its index. If not
//	// found, returns -1.
//	//
//	// If the name is found outside of the immediately enclosing function, this
//	// will flatten the closure and add upvalues to all of the intermediate
//	// functions so that it gets walked down to this one.
//	//
//	// If it reaches a method boundary, this stops and returns -1 since methods do
//	// not close over local variables.
func findUpvalue(tls *libc.TLS, compiler uintptr, name uintptr, length int32) (r int32) {
	var local, upvalue int32
	_, _ = local, upvalue
	// If we are at the top level, we didn't find it.
	if (*Compiler)(unsafe.Pointer(compiler)).Fparent == libc.UintptrFromInt32(0) {
		return -int32(1)
	}
	// If we hit the method boundary (and the name isn't a static field), then
	// stop looking for it. We'll instead treat it as a self send.
	if libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) != int32('_') && (*sCompiler)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparent)).FenclosingClass != libc.UintptrFromInt32(0) {
		return -int32(1)
	}
	// See if it's a local variable in the immediately enclosing function.
	local = resolveLocal(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparent, name, length)
	if local != -int32(1) {
		// Mark the local as an upvalue so we know to close it when it goes out of
		// scope.
		(*(*Local)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparent + 16 + uintptr(local)*24))).FisUpvalue = uint8(true1)
		return addUpvalue(tls, compiler, uint8(true1), local)
	}
	// See if it's an upvalue in the immediately enclosing function. In other
	// words, if it's a local variable in a non-immediately enclosing function.
	// This "flattens" closures automatically: it adds upvalues to all of the
	// intermediate functions to get from the function where a local is declared
	// all the way into the possibly deeply nested function that is closing over
	// it.
	upvalue = findUpvalue(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparent, name, length)
	if upvalue != -int32(1) {
		return addUpvalue(tls, compiler, uint8(false1), upvalue)
	}
	// If we got here, we walked all the way up the parent chain and couldn't
	// find it.
	return -int32(1)
}

// C documentation
//
//	// Look up [name] in the current scope to see what variable it refers to.
//	// Returns the variable either in local scope, or the enclosing function's
//	// upvalue list. Does not search the module scope. Returns a variable with
//	// index -1 if not found.
func resolveNonmodule(tls *libc.TLS, compiler uintptr, name uintptr, length int32) (r Variable) {
	var variable Variable
	_ = variable
	variable.Fscope = int32(SCOPE_LOCAL)
	variable.Findex = resolveLocal(tls, compiler, name, length)
	if variable.Findex != -int32(1) {
		return variable
	}
	// Tt's not a local, so guess that it's an upvalue.
	variable.Fscope = int32(SCOPE_UPVALUE)
	variable.Findex = findUpvalue(tls, compiler, name, length)
	return variable
}

// C documentation
//
//	// Look up [name] in the current scope to see what variable it refers to.
//	// Returns the variable either in module scope, local scope, or the enclosing
//	// function's upvalue list. Returns a variable with index -1 if not found.
func resolveName(tls *libc.TLS, compiler uintptr, name uintptr, length int32) (r Variable) {
	var variable Variable
	_ = variable
	variable = resolveNonmodule(tls, compiler, name, length)
	if variable.Findex != -int32(1) {
		return variable
	}
	variable.Fscope = int32(SCOPE_MODULE)
	variable.Findex = XwrenSymbolTableFind(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fmodule+40, name, libc.Uint64FromInt32(length))
	return variable
}

func loadLocal(tls *libc.TLS, compiler uintptr, slot int32) {
	if slot <= int32(8) {
		emitOp(tls, compiler, int32(CODE_LOAD_LOCAL_0)+slot)
		return
	}
	emitByteArg(tls, compiler, int32(CODE_LOAD_LOCAL), slot)
}

// C documentation
//
//	// Finishes [compiler], which is compiling a function, method, or chunk of top
//	// level code. If there is a parent compiler, then this emits code in the
//	// parent compiler to load the resulting function.
func endCompiler(tls *libc.TLS, compiler uintptr, debugName uintptr, debugNameLength int32) (r uintptr) {
	var constant, i, v2 int32
	_, _, _ = constant, i, v2
	// If we hit an error, don't finish the function since it's borked anyway.
	if (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).FhasError != 0 {
		(*WrenVM)(unsafe.Pointer((*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm)).Fcompiler = (*Compiler)(unsafe.Pointer(compiler)).Fparent
		return libc.UintptrFromInt32(0)
	}
	// Mark the end of the bytecode. Since it may contain multiple early returns,
	// we can't rely on CODE_RETURN to tell us we're at the end.
	emitOp(tls, compiler, int32(CODE_END))
	XwrenFunctionBindName(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, (*Compiler)(unsafe.Pointer(compiler)).Ffn, debugName, debugNameLength)
	// In the function that contains this one, load the resulting function object.
	if (*Compiler)(unsafe.Pointer(compiler)).Fparent != libc.UintptrFromInt32(0) {
		constant = addConstant(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparent, wrenObjectToValue(tls, (*Compiler)(unsafe.Pointer(compiler)).Ffn))
		// Wrap the function in a closure. We do this even if it has no upvalues so
		// that the VM can uniformly assume all called objects are closures. This
		// makes creating a function a little slower, but makes invoking them
		// faster. Given that functions are invoked more often than they are
		// created, this is a win.
		emitShortArg(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparent, int32(CODE_CLOSURE), constant)
		// Emit arguments for each upvalue to know whether to capture a local or
		// an upvalue.
		i = 0
		for {
			if !(i < (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).FnumUpvalues) {
				break
			}
			if (*(*CompilerUpvalue)(unsafe.Pointer(compiler + 6164 + uintptr(i)*8))).FisLocal != 0 {
				v2 = int32(1)
			} else {
				v2 = 0
			}
			emitByte(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparent, v2)
			emitByte(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparent, (*(*CompilerUpvalue)(unsafe.Pointer(compiler + 6164 + uintptr(i)*8))).Findex)
			goto _1
		_1:
			;
			i++
		}
	}
	// Pop this compiler off the stack.
	(*WrenVM)(unsafe.Pointer((*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm)).Fcompiler = (*Compiler)(unsafe.Pointer(compiler)).Fparent
	return (*Compiler)(unsafe.Pointer(compiler)).Ffn
}

// Grammar ---------------------------------------------------------------------

type Precedence = int32

const PREC_NONE = 0
const PREC_LOWEST = 1
const PREC_ASSIGNMENT = 2
const // =
PREC_CONDITIONAL = 3
const // ?:
PREC_LOGICAL_OR = 4
const // ||
PREC_LOGICAL_AND = 5
const // &&
PREC_EQUALITY = 6
const // == !=
PREC_IS = 7
const // is
PREC_COMPARISON = 8
const // < > <= >=
PREC_BITWISE_OR = 9
const // |
PREC_BITWISE_XOR = 10
const // ^
PREC_BITWISE_AND = 11
const // &
PREC_BITWISE_SHIFT = 12
const // << >>
PREC_RANGE = 13
const // .. ...
PREC_TERM = 14
const // + -
PREC_FACTOR = 15
const // * / %
PREC_UNARY = 16
const // unary - ! ~
PREC_CALL = 17
const // . () []
PREC_PRIMARY = 18

type GrammarFn = uintptr

type SignatureFn = uintptr

type GrammarRule = struct {
	Fprefix     GrammarFn
	Finfix      GrammarFn
	Fmethod     SignatureFn
	Fprecedence Precedence
	Fname       uintptr
}

// C documentation
//
//	// Replaces the placeholder argument for a previous CODE_JUMP or CODE_JUMP_IF
//	// instruction with an offset that jumps to the current end of bytecode.
func patchJump(tls *libc.TLS, compiler uintptr, offset int32) {
	var jump int32
	_ = jump
	// -2 to adjust for the bytecode for the jump offset itself.
	jump = (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fcode.Fcount - offset - int32(2)
	if jump > libc.Int32FromInt32(1)<<libc.Int32FromInt32(16) {
		error1(tls, compiler, __ccgo_ts+980, 0)
	}
	*(*uint8_t)(unsafe.Pointer((*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fcode.Fdata + uintptr(offset))) = libc.Uint8FromInt32(jump >> int32(8) & int32(0xff))
	*(*uint8_t)(unsafe.Pointer((*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fcode.Fdata + uintptr(offset+int32(1)))) = libc.Uint8FromInt32(jump & int32(0xff))
}

// C documentation
//
//	// Parses a block body, after the initial "{" has been consumed.
//	//
//	// Returns true if it was a expression body, false if it was a statement body.
//	// (More precisely, returns true if a value was left on the stack. An empty
//	// block returns false.)
func finishBlock(tls *libc.TLS, compiler uintptr) (r uint8) {
	// Empty blocks do nothing.
	if match(tls, compiler, int32(TOKEN_RIGHT_BRACE)) != 0 {
		return uint8(false1)
	}
	// If there's no line after the "{", it's a single-expression body.
	if !(matchLine(tls, compiler) != 0) {
		expression(tls, compiler)
		consume(tls, compiler, int32(TOKEN_RIGHT_BRACE), __ccgo_ts+1008)
		return uint8(true1)
	}
	// Empty blocks (with just a newline inside) do nothing.
	if match(tls, compiler, int32(TOKEN_RIGHT_BRACE)) != 0 {
		return uint8(false1)
	}
	// Compile the definition list.
	for cond := true; cond; cond = peek(tls, compiler) != int32(TOKEN_RIGHT_BRACE) && peek(tls, compiler) != int32(TOKEN_EOF) {
		definition(tls, compiler)
		consumeLine(tls, compiler, __ccgo_ts+1036)
	}
	consume(tls, compiler, int32(TOKEN_RIGHT_BRACE), __ccgo_ts+1008)
	return uint8(false1)
}

// C documentation
//
//	// Parses a method or function body, after the initial "{" has been consumed.
//	//
//	// If [Compiler->isInitializer] is `true`, this is the body of a constructor
//	// initializer. In that case, this adds the code to ensure it returns `this`.
func finishBody(tls *libc.TLS, compiler uintptr) {
	var isExpressionBody uint8
	_ = isExpressionBody
	isExpressionBody = finishBlock(tls, compiler)
	if (*Compiler)(unsafe.Pointer(compiler)).FisInitializer != 0 {
		// If the initializer body evaluates to a value, discard it.
		if isExpressionBody != 0 {
			emitOp(tls, compiler, int32(CODE_POP))
		}
		// The receiver is always stored in the first local slot.
		emitOp(tls, compiler, int32(CODE_LOAD_LOCAL_0))
	} else {
		if !(isExpressionBody != 0) {
			// Implicitly return null in statement bodies.
			emitOp(tls, compiler, int32(CODE_NULL))
		}
	}
	emitOp(tls, compiler, int32(CODE_RETURN))
}

// C documentation
//
//	// The VM can only handle a certain number of parameters, so check that we
//	// haven't exceeded that and give a usable error.
func validateNumParameters(tls *libc.TLS, compiler uintptr, numArgs int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	if numArgs == libc.Int32FromInt32(MAX_PARAMETERS)+libc.Int32FromInt32(1) {
		// Only show an error at exactly max + 1 so that we can keep parsing the
		// parameters and minimize cascaded errors.
		error1(tls, compiler, __ccgo_ts+1068, libc.VaList(bp+8, int32(MAX_PARAMETERS)))
	}
}

// C documentation
//
//	// Parses the rest of a comma-separated parameter list after the opening
//	// delimeter. Updates `arity` in [signature] with the number of parameters.
func finishParameterList(tls *libc.TLS, compiler uintptr, signature uintptr) {
	var v1 int32
	var v2 uintptr
	_, _ = v1, v2
	for cond := true; cond; cond = match(tls, compiler, int32(TOKEN_COMMA)) != 0 {
		ignoreNewlines(tls, compiler)
		v2 = signature + 16
		*(*int32)(unsafe.Pointer(v2))++
		v1 = *(*int32)(unsafe.Pointer(v2))
		validateNumParameters(tls, compiler, v1)
		// Define a local variable in the method for the parameter.
		declareNamedVariable(tls, compiler)
	}
}

// C documentation
//
//	// Gets the symbol for a method [name] with [length].
func methodSymbol(tls *libc.TLS, compiler uintptr, name uintptr, length int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var symbol int32
	_ = symbol
	symbol = XwrenSymbolTableEnsure(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm+336, name, libc.Uint64FromInt32(length))
	if symbol > int32(MAX_METHODS) {
		error1(tls, compiler, __ccgo_ts+1113, libc.VaList(bp+8, int32(MAX_METHODS)))
	}
	return symbol
}

// C documentation
//
//	// Appends characters to [name] (and updates [length]) for [numParams] "_"
//	// surrounded by [leftBracket] and [rightBracket].
func signatureParameterList(tls *libc.TLS, name uintptr, length uintptr, numParams int32, leftBracket uint8, rightBracket uint8) {
	var i, v1, v4, v6, v8 int32
	var v2, v5, v7, v9 uintptr
	_, _, _, _, _, _, _, _, _ = i, v1, v2, v4, v5, v6, v7, v8, v9
	v2 = length
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2))++
	*(*uint8)(unsafe.Pointer(name + uintptr(v1))) = leftBracket
	// This function may be called with too many parameters. When that happens,
	// a compile error has already been reported, but we need to make sure we
	// don't overflow the string too, hence the MAX_PARAMETERS check.
	i = 0
	for {
		if !(i < numParams && i < int32(MAX_PARAMETERS)) {
			break
		}
		if i > 0 {
			v5 = length
			v4 = *(*int32)(unsafe.Pointer(v5))
			*(*int32)(unsafe.Pointer(v5))++
			*(*uint8)(unsafe.Pointer(name + uintptr(v4))) = uint8(',')
		}
		v7 = length
		v6 = *(*int32)(unsafe.Pointer(v7))
		*(*int32)(unsafe.Pointer(v7))++
		*(*uint8)(unsafe.Pointer(name + uintptr(v6))) = uint8('_')
		goto _3
	_3:
		;
		i++
	}
	v9 = length
	v8 = *(*int32)(unsafe.Pointer(v9))
	*(*int32)(unsafe.Pointer(v9))++
	*(*uint8)(unsafe.Pointer(name + uintptr(v8))) = rightBracket
}

// C documentation
//
//	// Fills [name] with the stringified version of [signature] and updates
//	// [length] to the resulting length.
func signatureToString(tls *libc.TLS, signature uintptr, name uintptr, length uintptr) {
	var v1, v3 int32
	var v2, v4 uintptr
	_, _, _, _ = v1, v2, v3, v4
	*(*int32)(unsafe.Pointer(length)) = 0
	// Build the full name from the signature.
	libc.Xmemcpy(tls, name+uintptr(*(*int32)(unsafe.Pointer(length))), (*Signature)(unsafe.Pointer(signature)).Fname, libc.Uint64FromInt32((*Signature)(unsafe.Pointer(signature)).Flength))
	*(*int32)(unsafe.Pointer(length)) += (*Signature)(unsafe.Pointer(signature)).Flength
	switch (*Signature)(unsafe.Pointer(signature)).Ftype1 {
	case int32(SIG_METHOD):
		signatureParameterList(tls, name, length, (*Signature)(unsafe.Pointer(signature)).Farity, uint8('('), uint8(')'))
	case int32(SIG_GETTER):
		// The signature is just the name.
	case int32(SIG_SETTER):
		v2 = length
		v1 = *(*int32)(unsafe.Pointer(v2))
		*(*int32)(unsafe.Pointer(v2))++
		*(*uint8)(unsafe.Pointer(name + uintptr(v1))) = uint8('=')
		signatureParameterList(tls, name, length, int32(1), uint8('('), uint8(')'))
	case int32(SIG_SUBSCRIPT):
		signatureParameterList(tls, name, length, (*Signature)(unsafe.Pointer(signature)).Farity, uint8('['), uint8(']'))
	case int32(SIG_SUBSCRIPT_SETTER):
		signatureParameterList(tls, name, length, (*Signature)(unsafe.Pointer(signature)).Farity-int32(1), uint8('['), uint8(']'))
		v4 = length
		v3 = *(*int32)(unsafe.Pointer(v4))
		*(*int32)(unsafe.Pointer(v4))++
		*(*uint8)(unsafe.Pointer(name + uintptr(v3))) = uint8('=')
		signatureParameterList(tls, name, length, int32(1), uint8('('), uint8(')'))
	case int32(SIG_INITIALIZER):
		libc.Xmemcpy(tls, name, __ccgo_ts+1141, uint64(5))
		libc.Xmemcpy(tls, name+uintptr(5), (*Signature)(unsafe.Pointer(signature)).Fname, libc.Uint64FromInt32((*Signature)(unsafe.Pointer(signature)).Flength))
		*(*int32)(unsafe.Pointer(length)) = int32(5) + (*Signature)(unsafe.Pointer(signature)).Flength
		signatureParameterList(tls, name, length, (*Signature)(unsafe.Pointer(signature)).Farity, uint8('('), uint8(')'))
		break
	}
	*(*uint8)(unsafe.Pointer(name + uintptr(*(*int32)(unsafe.Pointer(length))))) = uint8('\000')
}

// C documentation
//
//	// Gets the symbol for a method with [signature].
func signatureSymbol(tls *libc.TLS, compiler uintptr, signature uintptr) (r int32) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var _ /* length at bp+104 */ int32
	var _ /* name at bp+0 */ [102]uint8
	signatureToString(tls, signature, bp, bp+104)
	return methodSymbol(tls, compiler, bp, *(*int32)(unsafe.Pointer(bp + 104)))
}

// C documentation
//
//	// Returns a signature with [type] whose name is from the last consumed token.
func signatureFromToken(tls *libc.TLS, compiler uintptr, type1 SignatureType) (r Signature) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var signature Signature
	var token uintptr
	_, _ = signature, token
	// Get the token for the method name.
	token = (*Compiler)(unsafe.Pointer(compiler)).Fparser + 112
	signature.Fname = (*Token)(unsafe.Pointer(token)).Fstart
	signature.Flength = (*Token)(unsafe.Pointer(token)).Flength
	signature.Ftype1 = type1
	signature.Farity = 0
	if signature.Flength > int32(MAX_METHOD_NAME) {
		error1(tls, compiler, __ccgo_ts+1147, libc.VaList(bp+8, int32(MAX_METHOD_NAME)))
		signature.Flength = int32(MAX_METHOD_NAME)
	}
	return signature
}

// C documentation
//
//	// Parses a comma-separated list of arguments. Modifies [signature] to include
//	// the arity of the argument list.
func finishArgumentList(tls *libc.TLS, compiler uintptr, signature uintptr) {
	var v1 int32
	var v2 uintptr
	_, _ = v1, v2
	for cond := true; cond; cond = match(tls, compiler, int32(TOKEN_COMMA)) != 0 {
		ignoreNewlines(tls, compiler)
		v2 = signature + 16
		*(*int32)(unsafe.Pointer(v2))++
		v1 = *(*int32)(unsafe.Pointer(v2))
		validateNumParameters(tls, compiler, v1)
		expression(tls, compiler)
	}
	// Allow a newline before the closing delimiter.
	ignoreNewlines(tls, compiler)
}

// C documentation
//
//	// Compiles a method call with [signature] using [instruction].
func callSignature(tls *libc.TLS, compiler uintptr, instruction Code, signature uintptr) {
	var symbol int32
	_ = symbol
	symbol = signatureSymbol(tls, compiler, signature)
	emitShortArg(tls, compiler, instruction+(*Signature)(unsafe.Pointer(signature)).Farity, symbol)
	if instruction == int32(CODE_SUPER_0) {
		// Super calls need to be statically bound to the class's superclass. This
		// ensures we call the right method even when a method containing a super
		// call is inherited by another subclass.
		//
		// We bind it at class definition time by storing a reference to the
		// superclass in a constant. So, here, we create a slot in the constant
		// table and store NULL in it. When the method is bound, we'll look up the
		// superclass then and store it in the constant slot.
		emitShort(tls, compiler, addConstant(tls, compiler, libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))))
	}
}

// C documentation
//
//	// Compiles a method call with [numArgs] for a method with [name] with [length].
func callMethod(tls *libc.TLS, compiler uintptr, numArgs int32, name uintptr, length int32) {
	var symbol int32
	_ = symbol
	symbol = methodSymbol(tls, compiler, name, length)
	emitShortArg(tls, compiler, int32(CODE_CALL_0)+numArgs, symbol)
}

// C documentation
//
//	// Compiles an (optional) argument list for a method call with [methodSignature]
//	// and then calls it.
func methodCall(tls *libc.TLS, compiler uintptr, instruction Code, signature uintptr) {
	bp := tls.Alloc(8448)
	defer tls.Free(8448)
	var _ /* blockLength at bp+8440 */ int32
	var _ /* blockName at bp+8320 */ [117]uint8
	var _ /* called at bp+0 */ Signature
	var _ /* fnCompiler at bp+24 */ Compiler
	var _ /* fnSignature at bp+8296 */ Signature
	// Make a new signature that contains the updated arity and type based on
	// the arguments we find.
	*(*Signature)(unsafe.Pointer(bp)) = Signature{
		Fname:   (*Signature)(unsafe.Pointer(signature)).Fname,
		Flength: (*Signature)(unsafe.Pointer(signature)).Flength,
		Ftype1:  int32(SIG_GETTER),
	}
	// Parse the argument list, if any.
	if match(tls, compiler, int32(TOKEN_LEFT_PAREN)) != 0 {
		(*(*Signature)(unsafe.Pointer(bp))).Ftype1 = int32(SIG_METHOD)
		// Allow new line before an empty argument list
		ignoreNewlines(tls, compiler)
		// Allow empty an argument list.
		if peek(tls, compiler) != int32(TOKEN_RIGHT_PAREN) {
			finishArgumentList(tls, compiler, bp)
		}
		consume(tls, compiler, int32(TOKEN_RIGHT_PAREN), __ccgo_ts+1197)
	}
	// Parse the block argument, if any.
	if match(tls, compiler, int32(TOKEN_LEFT_BRACE)) != 0 {
		// Include the block argument in the arity.
		(*(*Signature)(unsafe.Pointer(bp))).Ftype1 = int32(SIG_METHOD)
		(*(*Signature)(unsafe.Pointer(bp))).Farity++
		initCompiler(tls, bp+24, (*Compiler)(unsafe.Pointer(compiler)).Fparser, compiler, uint8(false1))
		// Make a dummy signature to track the arity.
		*(*Signature)(unsafe.Pointer(bp + 8296)) = Signature{
			Fname: __ccgo_ts + 1225,
		}
		// Parse the parameter list, if any.
		if match(tls, compiler, int32(TOKEN_PIPE)) != 0 {
			finishParameterList(tls, bp+24, bp+8296)
			consume(tls, compiler, int32(TOKEN_PIPE), __ccgo_ts+1226)
		}
		(*ObjFn)(unsafe.Pointer((*(*Compiler)(unsafe.Pointer(bp + 24))).Ffn)).Farity = (*(*Signature)(unsafe.Pointer(bp + 8296))).Farity
		finishBody(tls, bp+24)
		signatureToString(tls, bp, bp+8320, bp+8440)
		libc.Xmemmove(tls, bp+8320+uintptr(*(*int32)(unsafe.Pointer(bp + 8440))), __ccgo_ts+1264, uint64(16))
		endCompiler(tls, bp+24, bp+8320, *(*int32)(unsafe.Pointer(bp + 8440))+int32(15))
	}
	// TODO: Allow Grace-style mixfix methods?
	// If this is a super() call for an initializer, make sure we got an actual
	// argument list.
	if (*Signature)(unsafe.Pointer(signature)).Ftype1 == int32(SIG_INITIALIZER) {
		if (*(*Signature)(unsafe.Pointer(bp))).Ftype1 != int32(SIG_METHOD) {
			error1(tls, compiler, __ccgo_ts+1280, 0)
		}
		(*(*Signature)(unsafe.Pointer(bp))).Ftype1 = int32(SIG_INITIALIZER)
	}
	callSignature(tls, compiler, instruction, bp)
}

// C documentation
//
//	// Compiles a call whose name is the previously consumed token. This includes
//	// getters, method calls with arguments, and setter calls.
func namedCall(tls *libc.TLS, compiler uintptr, canAssign uint8, instruction Code) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var _ /* signature at bp+0 */ Signature
	// Get the token for the method name.
	*(*Signature)(unsafe.Pointer(bp)) = signatureFromToken(tls, compiler, int32(SIG_GETTER))
	if canAssign != 0 && match(tls, compiler, int32(TOKEN_EQ)) != 0 {
		ignoreNewlines(tls, compiler)
		// Build the setter signature.
		(*(*Signature)(unsafe.Pointer(bp))).Ftype1 = int32(SIG_SETTER)
		(*(*Signature)(unsafe.Pointer(bp))).Farity = int32(1)
		// Compile the assigned value.
		expression(tls, compiler)
		callSignature(tls, compiler, instruction, bp)
	} else {
		methodCall(tls, compiler, instruction, bp)
		allowLineBeforeDot(tls, compiler)
	}
}

// C documentation
//
//	// Emits the code to load [variable] onto the stack.
func loadVariable(tls *libc.TLS, compiler uintptr, variable Variable) {
	switch variable.Fscope {
	case int32(SCOPE_LOCAL):
		loadLocal(tls, compiler, variable.Findex)
	case int32(SCOPE_UPVALUE):
		emitByteArg(tls, compiler, int32(CODE_LOAD_UPVALUE), variable.Findex)
	case int32(SCOPE_MODULE):
		emitShortArg(tls, compiler, int32(CODE_LOAD_MODULE_VAR), variable.Findex)
	default:
		libc.X__builtin_unreachable(tls)
	}
}

// C documentation
//
//	// Loads the receiver of the currently enclosing method. Correctly handles
//	// functions defined inside methods.
func loadThis(tls *libc.TLS, compiler uintptr) {
	loadVariable(tls, compiler, resolveNonmodule(tls, compiler, __ccgo_ts+195, int32(4)))
}

// C documentation
//
//	// Pushes the value for a module-level variable implicitly imported from core.
func loadCoreVariable(tls *libc.TLS, compiler uintptr, name uintptr) {
	var symbol int32
	_ = symbol
	symbol = XwrenSymbolTableFind(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fmodule+40, name, libc.Xstrlen(tls, name))
	emitShortArg(tls, compiler, int32(CODE_LOAD_MODULE_VAR), symbol)
}

// C documentation
//
//	// A parenthesized expression.
func grouping(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	expression(tls, compiler)
	consume(tls, compiler, int32(TOKEN_RIGHT_PAREN), __ccgo_ts+1333)
}

// C documentation
//
//	// A list literal.
func list(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	// Instantiate a new list.
	loadCoreVariable(tls, compiler, __ccgo_ts+1362)
	callMethod(tls, compiler, 0, __ccgo_ts+1367, int32(5))
	// Compile the list elements. Each one compiles to a ".add()" call.
	for cond := true; cond; cond = match(tls, compiler, int32(TOKEN_COMMA)) != 0 {
		ignoreNewlines(tls, compiler)
		// Stop if we hit the end of the list.
		if peek(tls, compiler) == int32(TOKEN_RIGHT_BRACKET) {
			break
		}
		// The element.
		expression(tls, compiler)
		callMethod(tls, compiler, int32(1), __ccgo_ts+1373, int32(11))
	}
	// Allow newlines before the closing ']'.
	ignoreNewlines(tls, compiler)
	consume(tls, compiler, int32(TOKEN_RIGHT_BRACKET), __ccgo_ts+1385)
}

// C documentation
//
//	// A map literal.
func map1(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	// Instantiate a new map.
	loadCoreVariable(tls, compiler, __ccgo_ts+1417)
	callMethod(tls, compiler, 0, __ccgo_ts+1367, int32(5))
	// Compile the map elements. Each one is compiled to just invoke the
	// subscript setter on the map.
	for cond := true; cond; cond = match(tls, compiler, int32(TOKEN_COMMA)) != 0 {
		ignoreNewlines(tls, compiler)
		// Stop if we hit the end of the map.
		if peek(tls, compiler) == int32(TOKEN_RIGHT_BRACE) {
			break
		}
		// The key.
		parsePrecedence(tls, compiler, int32(PREC_UNARY))
		consume(tls, compiler, int32(TOKEN_COLON), __ccgo_ts+1421)
		ignoreNewlines(tls, compiler)
		// The value.
		expression(tls, compiler)
		callMethod(tls, compiler, int32(2), __ccgo_ts+1447, int32(13))
	}
	// Allow newlines before the closing '}'.
	ignoreNewlines(tls, compiler)
	consume(tls, compiler, int32(TOKEN_RIGHT_BRACE), __ccgo_ts+1461)
}

// C documentation
//
//	// Unary operators like `-foo`.
func unaryOp(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	var rule uintptr
	_ = rule
	rule = getRule(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Ftype1)
	ignoreNewlines(tls, compiler)
	// Compile the argument.
	parsePrecedence(tls, compiler, int32(PREC_UNARY)+libc.Int32FromInt32(1))
	// Call the operator method on the left-hand side.
	callMethod(tls, compiler, 0, (*GrammarRule)(unsafe.Pointer(rule)).Fname, int32(1))
}

func boolean(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	var v1 int32
	_ = v1
	if (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Ftype1 == int32(TOKEN_FALSE) {
		v1 = int32(CODE_FALSE)
	} else {
		v1 = int32(CODE_TRUE)
	}
	emitOp(tls, compiler, v1)
}

// C documentation
//
//	// Walks the compiler chain to find the compiler for the nearest class
//	// enclosing this one. Returns NULL if not currently inside a class definition.
func getEnclosingClassCompiler(tls *libc.TLS, compiler uintptr) (r uintptr) {
	for compiler != libc.UintptrFromInt32(0) {
		if (*Compiler)(unsafe.Pointer(compiler)).FenclosingClass != libc.UintptrFromInt32(0) {
			return compiler
		}
		compiler = (*Compiler)(unsafe.Pointer(compiler)).Fparent
	}
	return libc.UintptrFromInt32(0)
}

// C documentation
//
//	// Walks the compiler chain to find the nearest class enclosing this one.
//	// Returns NULL if not currently inside a class definition.
func getEnclosingClass(tls *libc.TLS, compiler uintptr) (r uintptr) {
	var v1 uintptr
	_ = v1
	compiler = getEnclosingClassCompiler(tls, compiler)
	if compiler == libc.UintptrFromInt32(0) {
		v1 = libc.UintptrFromInt32(0)
	} else {
		v1 = (*Compiler)(unsafe.Pointer(compiler)).FenclosingClass
	}
	return v1
}

func field(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var enclosingClass uintptr
	var field1, v1, v2 int32
	var isLoad uint8
	_, _, _, _, _ = enclosingClass, field1, isLoad, v1, v2
	// Initialize it with a fake value so we can keep parsing and minimize the
	// number of cascaded errors.
	field1 = int32(MAX_FIELDS)
	enclosingClass = getEnclosingClass(tls, compiler)
	if enclosingClass == libc.UintptrFromInt32(0) {
		error1(tls, compiler, __ccgo_ts+1491, 0)
	} else {
		if (*ClassInfo)(unsafe.Pointer(enclosingClass)).FisForeign != 0 {
			error1(tls, compiler, __ccgo_ts+1547, 0)
		} else {
			if (*ClassInfo)(unsafe.Pointer(enclosingClass)).FinStatic != 0 {
				error1(tls, compiler, __ccgo_ts+1588, 0)
			} else {
				// Look up the field, or implicitly define it.
				field1 = XwrenSymbolTableEnsure(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, enclosingClass+24, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Fstart, libc.Uint64FromInt32((*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Flength))
				if field1 >= int32(MAX_FIELDS) {
					error1(tls, compiler, __ccgo_ts+1637, libc.VaList(bp+8, int32(MAX_FIELDS)))
				}
			}
		}
	}
	// If there's an "=" after a field name, it's an assignment.
	isLoad = uint8(true1)
	if canAssign != 0 && match(tls, compiler, int32(TOKEN_EQ)) != 0 {
		// Compile the right-hand side.
		expression(tls, compiler)
		isLoad = uint8(false1)
	}
	// If we're directly inside a method, use a more optimal instruction.
	if (*Compiler)(unsafe.Pointer(compiler)).Fparent != libc.UintptrFromInt32(0) && (*sCompiler)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparent)).FenclosingClass == enclosingClass {
		if isLoad != 0 {
			v1 = int32(CODE_LOAD_FIELD_THIS)
		} else {
			v1 = int32(CODE_STORE_FIELD_THIS)
		}
		emitByteArg(tls, compiler, v1, field1)
	} else {
		loadThis(tls, compiler)
		if isLoad != 0 {
			v2 = int32(CODE_LOAD_FIELD)
		} else {
			v2 = int32(CODE_STORE_FIELD)
		}
		emitByteArg(tls, compiler, v2, field1)
	}
	allowLineBeforeDot(tls, compiler)
}

// C documentation
//
//	// Compiles a read or assignment to [variable].
func bareName(tls *libc.TLS, compiler uintptr, canAssign uint8, variable Variable) {
	// If there's an "=" after a bare name, it's a variable assignment.
	if canAssign != 0 && match(tls, compiler, int32(TOKEN_EQ)) != 0 {
		// Compile the right-hand side.
		expression(tls, compiler)
		// Emit the store instruction.
		switch variable.Fscope {
		case int32(SCOPE_LOCAL):
			emitByteArg(tls, compiler, int32(CODE_STORE_LOCAL), variable.Findex)
		case int32(SCOPE_UPVALUE):
			emitByteArg(tls, compiler, int32(CODE_STORE_UPVALUE), variable.Findex)
		case int32(SCOPE_MODULE):
			emitShortArg(tls, compiler, int32(CODE_STORE_MODULE_VAR), variable.Findex)
		default:
			libc.X__builtin_unreachable(tls)
		}
		return
	}
	// Emit the load instruction.
	loadVariable(tls, compiler, variable)
	allowLineBeforeDot(tls, compiler)
}

func staticField(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	var classCompiler, token uintptr
	var symbol int32
	var variable Variable
	_, _, _, _ = classCompiler, symbol, token, variable
	classCompiler = getEnclosingClassCompiler(tls, compiler)
	if classCompiler == libc.UintptrFromInt32(0) {
		error1(tls, compiler, __ccgo_ts+1670, 0)
		return
	}
	// Look up the name in the scope chain.
	token = (*Compiler)(unsafe.Pointer(compiler)).Fparser + 112
	// If this is the first time we've seen this static field, implicitly
	// define it as a variable in the scope surrounding the class definition.
	if resolveLocal(tls, classCompiler, (*Token)(unsafe.Pointer(token)).Fstart, (*Token)(unsafe.Pointer(token)).Flength) == -int32(1) {
		symbol = declareVariable(tls, classCompiler, libc.UintptrFromInt32(0))
		// Implicitly initialize it to null.
		emitOp(tls, classCompiler, int32(CODE_NULL))
		defineVariable(tls, classCompiler, symbol)
	}
	// It definitely exists now, so resolve it properly. This is different from
	// the above resolveLocal() call because we may have already closed over it
	// as an upvalue.
	variable = resolveName(tls, compiler, (*Token)(unsafe.Pointer(token)).Fstart, (*Token)(unsafe.Pointer(token)).Flength)
	bareName(tls, compiler, canAssign, variable)
}

// C documentation
//
//	// Compiles a variable name or method call with an implicit receiver.
func name(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	var token uintptr
	var variable Variable
	_, _ = token, variable
	// Look for the name in the scope chain up to the nearest enclosing method.
	token = (*Compiler)(unsafe.Pointer(compiler)).Fparser + 112
	variable = resolveNonmodule(tls, compiler, (*Token)(unsafe.Pointer(token)).Fstart, (*Token)(unsafe.Pointer(token)).Flength)
	if variable.Findex != -int32(1) {
		bareName(tls, compiler, canAssign, variable)
		return
	}
	// TODO: The fact that we return above here if the variable is known and parse
	// an optional argument list below if not means that the grammar is not
	// context-free. A line of code in a method like "someName(foo)" is a parse
	// error if "someName" is a defined variable in the surrounding scope and not
	// if it isn't. Fix this. One option is to have "someName(foo)" always
	// resolve to a self-call if there is an argument list, but that makes
	// getters a little confusing.
	// If we're inside a method and the name is lowercase, treat it as a method
	// on this.
	if wrenIsLocalName(tls, (*Token)(unsafe.Pointer(token)).Fstart) != 0 && getEnclosingClass(tls, compiler) != libc.UintptrFromInt32(0) {
		loadThis(tls, compiler)
		namedCall(tls, compiler, canAssign, int32(CODE_CALL_0))
		return
	}
	// Otherwise, look for a module-level variable with the name.
	variable.Fscope = int32(SCOPE_MODULE)
	variable.Findex = XwrenSymbolTableFind(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fmodule+40, (*Token)(unsafe.Pointer(token)).Fstart, libc.Uint64FromInt32((*Token)(unsafe.Pointer(token)).Flength))
	if variable.Findex == -int32(1) {
		// Implicitly define a module-level variable in
		// the hopes that we get a real definition later.
		variable.Findex = XwrenDeclareVariable(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fmodule, (*Token)(unsafe.Pointer(token)).Fstart, libc.Uint64FromInt32((*Token)(unsafe.Pointer(token)).Flength), (*Token)(unsafe.Pointer(token)).Fline)
		if variable.Findex == -int32(2) {
			error1(tls, compiler, __ccgo_ts+753, 0)
		}
	}
	bareName(tls, compiler, canAssign, variable)
}

func null(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	emitOp(tls, compiler, int32(CODE_NULL))
}

// C documentation
//
//	// A number or string literal.
func literal(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	emitConstant(tls, compiler, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Fvalue)
}

// C documentation
//
//	// A string literal that contains interpolated expressions.
//	//
//	// Interpolation is syntactic sugar for calling ".join()" on a list. So the
//	// string:
//	//
//	//     "a %(b + c) d"
//	//
//	// is compiled roughly like:
//	//
//	//     ["a ", b + c, " d"].join()
func stringInterpolation(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	// Instantiate a new list.
	loadCoreVariable(tls, compiler, __ccgo_ts+1362)
	callMethod(tls, compiler, 0, __ccgo_ts+1367, int32(5))
	for cond := true; cond; cond = match(tls, compiler, int32(TOKEN_INTERPOLATION)) != 0 {
		// The opening string part.
		literal(tls, compiler, uint8(false1))
		callMethod(tls, compiler, int32(1), __ccgo_ts+1373, int32(11))
		// The interpolated expression.
		ignoreNewlines(tls, compiler)
		expression(tls, compiler)
		callMethod(tls, compiler, int32(1), __ccgo_ts+1373, int32(11))
		ignoreNewlines(tls, compiler)
	}
	// The trailing string part.
	consume(tls, compiler, int32(TOKEN_STRING), __ccgo_ts+1727)
	literal(tls, compiler, uint8(false1))
	callMethod(tls, compiler, int32(1), __ccgo_ts+1373, int32(11))
	// The list of interpolated parts.
	callMethod(tls, compiler, 0, __ccgo_ts+1763, int32(6))
}

func super_(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	var enclosingClass uintptr
	_ = enclosingClass
	enclosingClass = getEnclosingClass(tls, compiler)
	if enclosingClass == libc.UintptrFromInt32(0) {
		error1(tls, compiler, __ccgo_ts+1770, 0)
	}
	loadThis(tls, compiler)
	// TODO: Super operator calls.
	// TODO: There's no syntax for invoking a superclass constructor with a
	// different name from the enclosing one. Figure that out.
	// See if it's a named super call, or an unnamed one.
	if match(tls, compiler, int32(TOKEN_DOT)) != 0 {
		// Compile the superclass call.
		consume(tls, compiler, int32(TOKEN_NAME), __ccgo_ts+1810)
		namedCall(tls, compiler, canAssign, int32(CODE_SUPER_0))
	} else {
		if enclosingClass != libc.UintptrFromInt32(0) {
			// No explicit name, so use the name of the enclosing method. Make sure we
			// check that enclosingClass isn't NULL first. We've already reported the
			// error, but we don't want to crash here.
			methodCall(tls, compiler, int32(CODE_SUPER_0), (*ClassInfo)(unsafe.Pointer(enclosingClass)).Fsignature)
		}
	}
}

func this_(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	if getEnclosingClass(tls, compiler) == libc.UintptrFromInt32(0) {
		error1(tls, compiler, __ccgo_ts+1845, 0)
		return
	}
	loadThis(tls, compiler)
}

// C documentation
//
//	// Subscript or "array indexing" operator like `foo[bar]`.
func subscript(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var v1 int32
	var v2 uintptr
	var _ /* signature at bp+0 */ Signature
	_, _ = v1, v2
	*(*Signature)(unsafe.Pointer(bp)) = Signature{
		Fname:  __ccgo_ts + 1225,
		Ftype1: int32(SIG_SUBSCRIPT),
	}
	// Parse the argument list.
	finishArgumentList(tls, compiler, bp)
	consume(tls, compiler, int32(TOKEN_RIGHT_BRACKET), __ccgo_ts+1884)
	allowLineBeforeDot(tls, compiler)
	if canAssign != 0 && match(tls, compiler, int32(TOKEN_EQ)) != 0 {
		(*(*Signature)(unsafe.Pointer(bp))).Ftype1 = int32(SIG_SUBSCRIPT_SETTER)
		// Compile the assigned value.
		v2 = bp + 16
		*(*int32)(unsafe.Pointer(v2))++
		v1 = *(*int32)(unsafe.Pointer(v2))
		validateNumParameters(tls, compiler, v1)
		expression(tls, compiler)
	}
	callSignature(tls, compiler, int32(CODE_CALL_0), bp)
}

func call(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	ignoreNewlines(tls, compiler)
	consume(tls, compiler, int32(TOKEN_NAME), __ccgo_ts+1912)
	namedCall(tls, compiler, canAssign, int32(CODE_CALL_0))
}

func and_(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	var jump int32
	_ = jump
	ignoreNewlines(tls, compiler)
	// Skip the right argument if the left is false.
	jump = emitJump(tls, compiler, int32(CODE_AND))
	parsePrecedence(tls, compiler, int32(PREC_LOGICAL_AND))
	patchJump(tls, compiler, jump)
}

func or_(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	var jump int32
	_ = jump
	ignoreNewlines(tls, compiler)
	// Skip the right argument if the left is true.
	jump = emitJump(tls, compiler, int32(CODE_OR))
	parsePrecedence(tls, compiler, int32(PREC_LOGICAL_OR))
	patchJump(tls, compiler, jump)
}

func conditional(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	var elseJump, ifJump int32
	_, _ = elseJump, ifJump
	// Ignore newline after '?'.
	ignoreNewlines(tls, compiler)
	// Jump to the else branch if the condition is false.
	ifJump = emitJump(tls, compiler, int32(CODE_JUMP_IF))
	// Compile the then branch.
	parsePrecedence(tls, compiler, int32(PREC_CONDITIONAL))
	consume(tls, compiler, int32(TOKEN_COLON), __ccgo_ts+1942)
	ignoreNewlines(tls, compiler)
	// Jump over the else branch when the if branch is taken.
	elseJump = emitJump(tls, compiler, int32(CODE_JUMP))
	// Compile the else branch.
	patchJump(tls, compiler, ifJump)
	parsePrecedence(tls, compiler, int32(PREC_ASSIGNMENT))
	// Patch the jump over the else.
	patchJump(tls, compiler, elseJump)
}

func XinfixOp(tls *libc.TLS, compiler uintptr, canAssign uint8) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var rule uintptr
	var _ /* signature at bp+0 */ Signature
	_ = rule
	rule = getRule(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Ftype1)
	// An infix operator cannot end an expression.
	ignoreNewlines(tls, compiler)
	// Compile the right-hand side.
	parsePrecedence(tls, compiler, (*GrammarRule)(unsafe.Pointer(rule)).Fprecedence+libc.Int32FromInt32(1))
	// Call the operator method on the left-hand side.
	*(*Signature)(unsafe.Pointer(bp)) = Signature{
		Fname:   (*GrammarRule)(unsafe.Pointer(rule)).Fname,
		Flength: libc.Int32FromUint64(libc.Xstrlen(tls, (*GrammarRule)(unsafe.Pointer(rule)).Fname)),
		Farity:  int32(1),
	}
	callSignature(tls, compiler, int32(CODE_CALL_0), bp)
}

// C documentation
//
//	// Compiles a method signature for an infix operator.
func XinfixSignature(tls *libc.TLS, compiler uintptr, signature uintptr) {
	// Add the RHS parameter.
	(*Signature)(unsafe.Pointer(signature)).Ftype1 = int32(SIG_METHOD)
	(*Signature)(unsafe.Pointer(signature)).Farity = int32(1)
	// Parse the parameter name.
	consume(tls, compiler, int32(TOKEN_LEFT_PAREN), __ccgo_ts+1996)
	declareNamedVariable(tls, compiler)
	consume(tls, compiler, int32(TOKEN_RIGHT_PAREN), __ccgo_ts+2028)
}

// C documentation
//
//	// Compiles a method signature for an unary operator (i.e. "!").
func XunarySignature(tls *libc.TLS, compiler uintptr, signature uintptr) {
	// Do nothing. The name is already complete.
	(*Signature)(unsafe.Pointer(signature)).Ftype1 = int32(SIG_GETTER)
}

// C documentation
//
//	// Compiles a method signature for an operator that can either be unary or
//	// infix (i.e. "-").
func XmixedSignature(tls *libc.TLS, compiler uintptr, signature uintptr) {
	(*Signature)(unsafe.Pointer(signature)).Ftype1 = int32(SIG_GETTER)
	// If there is a parameter, it's an infix operator, otherwise it's unary.
	if match(tls, compiler, int32(TOKEN_LEFT_PAREN)) != 0 {
		// Add the RHS parameter.
		(*Signature)(unsafe.Pointer(signature)).Ftype1 = int32(SIG_METHOD)
		(*Signature)(unsafe.Pointer(signature)).Farity = int32(1)
		// Parse the parameter name.
		declareNamedVariable(tls, compiler)
		consume(tls, compiler, int32(TOKEN_RIGHT_PAREN), __ccgo_ts+2028)
	}
}

// C documentation
//
//	// Compiles an optional setter parameter in a method [signature].
//	//
//	// Returns `true` if it was a setter.
func maybeSetter(tls *libc.TLS, compiler uintptr, signature uintptr) (r uint8) {
	// See if it's a setter.
	if !(match(tls, compiler, int32(TOKEN_EQ)) != 0) {
		return uint8(false1)
	}
	// It's a setter.
	if (*Signature)(unsafe.Pointer(signature)).Ftype1 == int32(SIG_SUBSCRIPT) {
		(*Signature)(unsafe.Pointer(signature)).Ftype1 = int32(SIG_SUBSCRIPT_SETTER)
	} else {
		(*Signature)(unsafe.Pointer(signature)).Ftype1 = int32(SIG_SETTER)
	}
	// Parse the value parameter.
	consume(tls, compiler, int32(TOKEN_LEFT_PAREN), __ccgo_ts+2061)
	declareNamedVariable(tls, compiler)
	consume(tls, compiler, int32(TOKEN_RIGHT_PAREN), __ccgo_ts+2028)
	(*Signature)(unsafe.Pointer(signature)).Farity++
	return uint8(true1)
}

// C documentation
//
//	// Compiles a method signature for a subscript operator.
func XsubscriptSignature(tls *libc.TLS, compiler uintptr, signature uintptr) {
	(*Signature)(unsafe.Pointer(signature)).Ftype1 = int32(SIG_SUBSCRIPT)
	// The signature currently has "[" as its name since that was the token that
	// matched it. Clear that out.
	(*Signature)(unsafe.Pointer(signature)).Flength = 0
	// Parse the parameters inside the subscript.
	finishParameterList(tls, compiler, signature)
	consume(tls, compiler, int32(TOKEN_RIGHT_BRACKET), __ccgo_ts+2083)
	maybeSetter(tls, compiler, signature)
}

// C documentation
//
//	// Parses an optional parenthesized parameter list. Updates `type` and `arity`
//	// in [signature] to match what was parsed.
func parameterList(tls *libc.TLS, compiler uintptr, signature uintptr) {
	// The parameter list is optional.
	if !(match(tls, compiler, int32(TOKEN_LEFT_PAREN)) != 0) {
		return
	}
	(*Signature)(unsafe.Pointer(signature)).Ftype1 = int32(SIG_METHOD)
	// Allow new line before an empty argument list
	ignoreNewlines(tls, compiler)
	// Allow an empty parameter list.
	if match(tls, compiler, int32(TOKEN_RIGHT_PAREN)) != 0 {
		return
	}
	finishParameterList(tls, compiler, signature)
	consume(tls, compiler, int32(TOKEN_RIGHT_PAREN), __ccgo_ts+2112)
}

// C documentation
//
//	// Compiles a method signature for a named method or setter.
func XnamedSignature(tls *libc.TLS, compiler uintptr, signature uintptr) {
	(*Signature)(unsafe.Pointer(signature)).Ftype1 = int32(SIG_GETTER)
	// If it's a setter, it can't also have a parameter list.
	if maybeSetter(tls, compiler, signature) != 0 {
		return
	}
	// Regular named method with an optional parameter list.
	parameterList(tls, compiler, signature)
}

// C documentation
//
//	// Compiles a method signature for a constructor.
func XconstructorSignature(tls *libc.TLS, compiler uintptr, signature uintptr) {
	consume(tls, compiler, int32(TOKEN_NAME), __ccgo_ts+2141)
	// Capture the name.
	*(*Signature)(unsafe.Pointer(signature)) = signatureFromToken(tls, compiler, int32(SIG_INITIALIZER))
	if match(tls, compiler, int32(TOKEN_EQ)) != 0 {
		error1(tls, compiler, __ccgo_ts+2184, 0)
	}
	if !(match(tls, compiler, int32(TOKEN_LEFT_PAREN)) != 0) {
		error1(tls, compiler, __ccgo_ts+2218, 0)
		return
	}
	// Allow an empty parameter list.
	if match(tls, compiler, int32(TOKEN_RIGHT_PAREN)) != 0 {
		return
	}
	finishParameterList(tls, compiler, signature)
	consume(tls, compiler, int32(TOKEN_RIGHT_PAREN), __ccgo_ts+2112)
}

func init() {
	p := unsafe.Pointer(&Xrules)
	*(*uintptr)(unsafe.Add(p, 0)) = __ccgo_fp(grouping)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(list)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(subscript)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(XsubscriptSignature)
	*(*uintptr)(unsafe.Add(p, 160)) = __ccgo_fp(map1)
	*(*uintptr)(unsafe.Add(p, 288)) = __ccgo_fp(call)
	*(*uintptr)(unsafe.Add(p, 328)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 336)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 368)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 376)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 448)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 456)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 488)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 496)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 528)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 536)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 608)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 616)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 640)) = __ccgo_fp(unaryOp)
	*(*uintptr)(unsafe.Add(p, 648)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 656)) = __ccgo_fp(XmixedSignature)
	*(*uintptr)(unsafe.Add(p, 688)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 696)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 728)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 736)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 768)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 776)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 808)) = __ccgo_fp(or_)
	*(*uintptr)(unsafe.Add(p, 848)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 856)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 888)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 896)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 928)) = __ccgo_fp(and_)
	*(*uintptr)(unsafe.Add(p, 960)) = __ccgo_fp(unaryOp)
	*(*uintptr)(unsafe.Add(p, 976)) = __ccgo_fp(XunarySignature)
	*(*uintptr)(unsafe.Add(p, 1000)) = __ccgo_fp(unaryOp)
	*(*uintptr)(unsafe.Add(p, 1016)) = __ccgo_fp(XunarySignature)
	*(*uintptr)(unsafe.Add(p, 1048)) = __ccgo_fp(conditional)
	*(*uintptr)(unsafe.Add(p, 1128)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 1136)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 1168)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 1176)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 1208)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 1216)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 1248)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 1256)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 1288)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 1296)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 1328)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 1336)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 1496)) = __ccgo_fp(XconstructorSignature)
	*(*uintptr)(unsafe.Add(p, 1560)) = __ccgo_fp(boolean)
	*(*uintptr)(unsafe.Add(p, 1848)) = __ccgo_fp(XinfixOp)
	*(*uintptr)(unsafe.Add(p, 1856)) = __ccgo_fp(XinfixSignature)
	*(*uintptr)(unsafe.Add(p, 1880)) = __ccgo_fp(null)
	*(*uintptr)(unsafe.Add(p, 2000)) = __ccgo_fp(super_)
	*(*uintptr)(unsafe.Add(p, 2040)) = __ccgo_fp(this_)
	*(*uintptr)(unsafe.Add(p, 2080)) = __ccgo_fp(boolean)
	*(*uintptr)(unsafe.Add(p, 2200)) = __ccgo_fp(field)
	*(*uintptr)(unsafe.Add(p, 2240)) = __ccgo_fp(staticField)
	*(*uintptr)(unsafe.Add(p, 2280)) = __ccgo_fp(name)
	*(*uintptr)(unsafe.Add(p, 2296)) = __ccgo_fp(XnamedSignature)
	*(*uintptr)(unsafe.Add(p, 2320)) = __ccgo_fp(literal)
	*(*uintptr)(unsafe.Add(p, 2360)) = __ccgo_fp(literal)
	*(*uintptr)(unsafe.Add(p, 2400)) = __ccgo_fp(stringInterpolation)
}

// C documentation
//
//	// Gets the [GrammarRule] associated with tokens of [type].
func getRule(tls *libc.TLS, type1 TokenType) (r uintptr) {
	return uintptr(unsafe.Pointer(&Xrules)) + uintptr(type1)*40
}

// C documentation
//
//	// The main entrypoint for the top-down operator precedence parser.
func parsePrecedence(tls *libc.TLS, compiler uintptr, precedence Precedence) {
	var canAssign uint8
	var infix, prefix GrammarFn
	_, _, _ = canAssign, infix, prefix
	nextToken(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparser)
	prefix = Xrules[(*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Ftype1].Fprefix
	if prefix == libc.UintptrFromInt32(0) {
		error1(tls, compiler, __ccgo_ts+2252, 0)
		return
	}
	// Track if the precendence of the surrounding expression is low enough to
	// allow an assignment inside this one. We can't compile an assignment like
	// a normal expression because it requires us to handle the LHS specially --
	// it needs to be an lvalue, not an rvalue. So, for each of the kinds of
	// expressions that are valid lvalues -- names, subscripts, fields, etc. --
	// we pass in whether or not it appears in a context loose enough to allow
	// "=". If so, it will parse the "=" itself and handle it appropriately.
	canAssign = libc.BoolUint8(precedence <= int32(PREC_CONDITIONAL))
	(*(*func(*libc.TLS, uintptr, uint8))(unsafe.Pointer(&struct{ uintptr }{prefix})))(tls, compiler, canAssign)
	for precedence <= Xrules[(*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fcurrent.Ftype1].Fprecedence {
		nextToken(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparser)
		infix = Xrules[(*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Ftype1].Finfix
		(*(*func(*libc.TLS, uintptr, uint8))(unsafe.Pointer(&struct{ uintptr }{infix})))(tls, compiler, canAssign)
	}
}

// C documentation
//
//	// Parses an expression. Unlike statements, expressions leave a resulting value
//	// on the stack.
func expression(tls *libc.TLS, compiler uintptr) {
	parsePrecedence(tls, compiler, int32(PREC_LOWEST))
}

// C documentation
//
//	// Returns the number of bytes for the arguments to the instruction
//	// at [ip] in [fn]'s bytecode.
func getByteCountForArguments(tls *libc.TLS, bytecode uintptr, constants uintptr, ip int32) (r int32) {
	var constant int32
	var instruction Code
	var loadedFn uintptr
	_, _, _ = constant, instruction, loadedFn
	instruction = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(ip))))
	switch instruction {
	case int32(CODE_NULL):
		fallthrough
	case int32(CODE_FALSE):
		fallthrough
	case int32(CODE_TRUE):
		fallthrough
	case int32(CODE_POP):
		fallthrough
	case int32(CODE_CLOSE_UPVALUE):
		fallthrough
	case int32(CODE_RETURN):
		fallthrough
	case int32(CODE_END):
		fallthrough
	case int32(CODE_LOAD_LOCAL_0):
		fallthrough
	case int32(CODE_LOAD_LOCAL_1):
		fallthrough
	case int32(CODE_LOAD_LOCAL_2):
		fallthrough
	case int32(CODE_LOAD_LOCAL_3):
		fallthrough
	case int32(CODE_LOAD_LOCAL_4):
		fallthrough
	case int32(CODE_LOAD_LOCAL_5):
		fallthrough
	case int32(CODE_LOAD_LOCAL_6):
		fallthrough
	case int32(CODE_LOAD_LOCAL_7):
		fallthrough
	case int32(CODE_LOAD_LOCAL_8):
		fallthrough
	case int32(CODE_CONSTRUCT):
		fallthrough
	case int32(CODE_FOREIGN_CONSTRUCT):
		fallthrough
	case int32(CODE_FOREIGN_CLASS):
		fallthrough
	case int32(CODE_END_MODULE):
		fallthrough
	case int32(CODE_END_CLASS):
		return 0
	case int32(CODE_LOAD_LOCAL):
		fallthrough
	case int32(CODE_STORE_LOCAL):
		fallthrough
	case int32(CODE_LOAD_UPVALUE):
		fallthrough
	case int32(CODE_STORE_UPVALUE):
		fallthrough
	case int32(CODE_LOAD_FIELD_THIS):
		fallthrough
	case int32(CODE_STORE_FIELD_THIS):
		fallthrough
	case int32(CODE_LOAD_FIELD):
		fallthrough
	case int32(CODE_STORE_FIELD):
		fallthrough
	case int32(CODE_CLASS):
		return int32(1)
	case int32(CODE_CONSTANT):
		fallthrough
	case int32(CODE_LOAD_MODULE_VAR):
		fallthrough
	case int32(CODE_STORE_MODULE_VAR):
		fallthrough
	case int32(CODE_CALL_0):
		fallthrough
	case int32(CODE_CALL_1):
		fallthrough
	case int32(CODE_CALL_2):
		fallthrough
	case int32(CODE_CALL_3):
		fallthrough
	case int32(CODE_CALL_4):
		fallthrough
	case int32(CODE_CALL_5):
		fallthrough
	case int32(CODE_CALL_6):
		fallthrough
	case int32(CODE_CALL_7):
		fallthrough
	case int32(CODE_CALL_8):
		fallthrough
	case int32(CODE_CALL_9):
		fallthrough
	case int32(CODE_CALL_10):
		fallthrough
	case int32(CODE_CALL_11):
		fallthrough
	case int32(CODE_CALL_12):
		fallthrough
	case int32(CODE_CALL_13):
		fallthrough
	case int32(CODE_CALL_14):
		fallthrough
	case int32(CODE_CALL_15):
		fallthrough
	case int32(CODE_CALL_16):
		fallthrough
	case int32(CODE_JUMP):
		fallthrough
	case int32(CODE_LOOP):
		fallthrough
	case int32(CODE_JUMP_IF):
		fallthrough
	case int32(CODE_AND):
		fallthrough
	case int32(CODE_OR):
		fallthrough
	case int32(CODE_METHOD_INSTANCE):
		fallthrough
	case int32(CODE_METHOD_STATIC):
		fallthrough
	case int32(CODE_IMPORT_MODULE):
		fallthrough
	case int32(CODE_IMPORT_VARIABLE):
		return int32(2)
	case int32(CODE_SUPER_0):
		fallthrough
	case int32(CODE_SUPER_1):
		fallthrough
	case int32(CODE_SUPER_2):
		fallthrough
	case int32(CODE_SUPER_3):
		fallthrough
	case int32(CODE_SUPER_4):
		fallthrough
	case int32(CODE_SUPER_5):
		fallthrough
	case int32(CODE_SUPER_6):
		fallthrough
	case int32(CODE_SUPER_7):
		fallthrough
	case int32(CODE_SUPER_8):
		fallthrough
	case int32(CODE_SUPER_9):
		fallthrough
	case int32(CODE_SUPER_10):
		fallthrough
	case int32(CODE_SUPER_11):
		fallthrough
	case int32(CODE_SUPER_12):
		fallthrough
	case int32(CODE_SUPER_13):
		fallthrough
	case int32(CODE_SUPER_14):
		fallthrough
	case int32(CODE_SUPER_15):
		fallthrough
	case int32(CODE_SUPER_16):
		return int32(4)
	case int32(CODE_CLOSURE):
		constant = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(ip+int32(1)))))<<int32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(ip+int32(2)))))
		loadedFn = uintptr(*(*Value)(unsafe.Pointer(constants + uintptr(constant)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
		// There are two bytes for the constant, then two for each upvalue.
		return int32(2) + (*ObjFn)(unsafe.Pointer(loadedFn)).FnumUpvalues*int32(2)
	}
	libc.X__builtin_unreachable(tls)
	return 0
}

// C documentation
//
//	// Marks the beginning of a loop. Keeps track of the current instruction so we
//	// know what to loop back to at the end of the body.
func startLoop(tls *libc.TLS, compiler uintptr, loop uintptr) {
	(*Loop)(unsafe.Pointer(loop)).Fenclosing = (*Compiler)(unsafe.Pointer(compiler)).Floop
	(*Loop)(unsafe.Pointer(loop)).Fstart = (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fcode.Fcount - int32(1)
	(*Loop)(unsafe.Pointer(loop)).FscopeDepth = (*Compiler)(unsafe.Pointer(compiler)).FscopeDepth
	(*Compiler)(unsafe.Pointer(compiler)).Floop = loop
}

// C documentation
//
//	// Emits the [CODE_JUMP_IF] instruction used to test the loop condition and
//	// potentially exit the loop. Keeps track of the instruction so we can patch it
//	// later once we know where the end of the body is.
func testExitLoop(tls *libc.TLS, compiler uintptr) {
	(*Loop)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Floop)).FexitJump = emitJump(tls, compiler, int32(CODE_JUMP_IF))
}

// C documentation
//
//	// Compiles the body of the loop and tracks its extent so that contained "break"
//	// statements can be handled correctly.
func loopBody(tls *libc.TLS, compiler uintptr) {
	(*Loop)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Floop)).Fbody = (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fcode.Fcount
	statement(tls, compiler)
}

// C documentation
//
//	// Ends the current innermost loop. Patches up all jumps and breaks now that
//	// we know where the end of the loop is.
func endLoop(tls *libc.TLS, compiler uintptr) {
	var i, loopOffset int32
	_, _ = i, loopOffset
	// We don't check for overflow here since the forward jump over the loop body
	// will report an error for the same problem.
	loopOffset = (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fcode.Fcount - (*Loop)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Floop)).Fstart + int32(2)
	emitShortArg(tls, compiler, int32(CODE_LOOP), loopOffset)
	patchJump(tls, compiler, (*Loop)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Floop)).FexitJump)
	// Find any break placeholder instructions (which will be CODE_END in the
	// bytecode) and replace them with real jumps.
	i = (*Loop)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Floop)).Fbody
	for i < (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fcode.Fcount {
		if libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer((*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fcode.Fdata + uintptr(i)))) == int32(CODE_END) {
			*(*uint8_t)(unsafe.Pointer((*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fcode.Fdata + uintptr(i))) = uint8(CODE_JUMP)
			patchJump(tls, compiler, i+int32(1))
			i += int32(3)
		} else {
			// Skip this instruction and its arguments.
			i += int32(1) + getByteCountForArguments(tls, (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fcode.Fdata, (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fconstants.Fdata, i)
		}
	}
	(*Compiler)(unsafe.Pointer(compiler)).Floop = (*Loop)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Floop)).Fenclosing
}

func forStatement(tls *libc.TLS, compiler uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var iterSlot, length, seqSlot int32
	var name uintptr
	var _ /* loop at bp+0 */ Loop
	_, _, _, _ = iterSlot, length, name, seqSlot
	// A for statement like:
	//
	//     for (i in sequence.expression) {
	//       System.print(i)
	//     }
	//
	// Is compiled to bytecode almost as if the source looked like this:
	//
	//     {
	//       var seq_ = sequence.expression
	//       var iter_
	//       while (iter_ = seq_.iterate(iter_)) {
	//         var i = seq_.iteratorValue(iter_)
	//         System.print(i)
	//       }
	//     }
	//
	// It's not exactly this, because the synthetic variables `seq_` and `iter_`
	// actually get names that aren't valid Wren identfiers, but that's the basic
	// idea.
	//
	// The important parts are:
	// - The sequence expression is only evaluated once.
	// - The .iterate() method is used to advance the iterator and determine if
	//   it should exit the loop.
	// - The .iteratorValue() method is used to get the value at the current
	//   iterator position.
	// Create a scope for the hidden local variables used for the iterator.
	pushScope(tls, compiler)
	consume(tls, compiler, int32(TOKEN_LEFT_PAREN), __ccgo_ts+2273)
	consume(tls, compiler, int32(TOKEN_NAME), __ccgo_ts+2297)
	// Remember the name of the loop variable.
	name = (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Fstart
	length = (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Flength
	consume(tls, compiler, int32(TOKEN_IN), __ccgo_ts+2328)
	ignoreNewlines(tls, compiler)
	// Evaluate the sequence expression and store it in a hidden local variable.
	// The space in the variable name ensures it won't collide with a user-defined
	// variable.
	expression(tls, compiler)
	// Verify that there is space to hidden local variables.
	// Note that we expect only two addLocal calls next to each other in the
	// following code.
	if (*Compiler)(unsafe.Pointer(compiler)).FnumLocals+int32(2) > int32(MAX_LOCALS) {
		error1(tls, compiler, __ccgo_ts+2361, libc.VaList(bp+32, int32(MAX_LOCALS)))
		return
	}
	seqSlot = addLocal(tls, compiler, __ccgo_ts+2465, int32(4))
	// Create another hidden local for the iterator object.
	null(tls, compiler, uint8(false1))
	iterSlot = addLocal(tls, compiler, __ccgo_ts+2470, int32(5))
	consume(tls, compiler, int32(TOKEN_RIGHT_PAREN), __ccgo_ts+2476)
	startLoop(tls, compiler, bp)
	// Advance the iterator by calling the ".iterate" method on the sequence.
	loadLocal(tls, compiler, seqSlot)
	loadLocal(tls, compiler, iterSlot)
	// Update and test the iterator.
	callMethod(tls, compiler, int32(1), __ccgo_ts+2510, int32(10))
	emitByteArg(tls, compiler, int32(CODE_STORE_LOCAL), iterSlot)
	testExitLoop(tls, compiler)
	// Get the current value in the sequence by calling ".iteratorValue".
	loadLocal(tls, compiler, seqSlot)
	loadLocal(tls, compiler, iterSlot)
	callMethod(tls, compiler, int32(1), __ccgo_ts+2521, int32(16))
	// Bind the loop variable in its own scope. This ensures we get a fresh
	// variable each iteration so that closures for it don't all see the same one.
	pushScope(tls, compiler)
	addLocal(tls, compiler, name, length)
	loopBody(tls, compiler)
	// Loop variable.
	popScope(tls, compiler)
	endLoop(tls, compiler)
	// Hidden variables.
	popScope(tls, compiler)
}

func ifStatement(tls *libc.TLS, compiler uintptr) {
	var elseJump, ifJump int32
	_, _ = elseJump, ifJump
	// Compile the condition.
	consume(tls, compiler, int32(TOKEN_LEFT_PAREN), __ccgo_ts+2538)
	expression(tls, compiler)
	consume(tls, compiler, int32(TOKEN_RIGHT_PAREN), __ccgo_ts+2561)
	// Jump to the else branch if the condition is false.
	ifJump = emitJump(tls, compiler, int32(CODE_JUMP_IF))
	// Compile the then branch.
	statement(tls, compiler)
	// Compile the else branch if there is one.
	if match(tls, compiler, int32(TOKEN_ELSE)) != 0 {
		// Jump over the else branch when the if branch is taken.
		elseJump = emitJump(tls, compiler, int32(CODE_JUMP))
		patchJump(tls, compiler, ifJump)
		statement(tls, compiler)
		// Patch the jump over the else.
		patchJump(tls, compiler, elseJump)
	} else {
		patchJump(tls, compiler, ifJump)
	}
}

func whileStatement(tls *libc.TLS, compiler uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var _ /* loop at bp+0 */ Loop
	startLoop(tls, compiler, bp)
	// Compile the condition.
	consume(tls, compiler, int32(TOKEN_LEFT_PAREN), __ccgo_ts+2592)
	expression(tls, compiler)
	consume(tls, compiler, int32(TOKEN_RIGHT_PAREN), __ccgo_ts+2618)
	testExitLoop(tls, compiler)
	loopBody(tls, compiler)
	endLoop(tls, compiler)
}

// C documentation
//
//	// Compiles a simple statement. These can only appear at the top-level or
//	// within curly blocks. Simple statements exclude variable binding statements
//	// like "var" and "class" which are not allowed directly in places like the
//	// branches of an "if" statement.
//	//
//	// Unlike expressions, statements do not leave a value on the stack.
func statement(tls *libc.TLS, compiler uintptr) {
	var loopOffset, v1 int32
	var result Code
	_, _, _ = loopOffset, result, v1
	if match(tls, compiler, int32(TOKEN_BREAK)) != 0 {
		if (*Compiler)(unsafe.Pointer(compiler)).Floop == libc.UintptrFromInt32(0) {
			error1(tls, compiler, __ccgo_ts+2652, 0)
			return
		}
		// Since we will be jumping out of the scope, make sure any locals in it
		// are discarded first.
		discardLocals(tls, compiler, (*Loop)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Floop)).FscopeDepth+int32(1))
		// Emit a placeholder instruction for the jump to the end of the body. When
		// we're done compiling the loop body and know where the end is, we'll
		// replace these with `CODE_JUMP` instructions with appropriate offsets.
		// We use `CODE_END` here because that can't occur in the middle of
		// bytecode.
		emitJump(tls, compiler, int32(CODE_END))
	} else {
		if match(tls, compiler, int32(TOKEN_CONTINUE)) != 0 {
			if (*Compiler)(unsafe.Pointer(compiler)).Floop == libc.UintptrFromInt32(0) {
				error1(tls, compiler, __ccgo_ts+2690, 0)
				return
			}
			// Since we will be jumping out of the scope, make sure any locals in it
			// are discarded first.
			discardLocals(tls, compiler, (*Loop)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Floop)).FscopeDepth+int32(1))
			// emit a jump back to the top of the loop
			loopOffset = (*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fcode.Fcount - (*Loop)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Floop)).Fstart + int32(2)
			emitShortArg(tls, compiler, int32(CODE_LOOP), loopOffset)
		} else {
			if match(tls, compiler, int32(TOKEN_FOR)) != 0 {
				forStatement(tls, compiler)
			} else {
				if match(tls, compiler, int32(TOKEN_IF)) != 0 {
					ifStatement(tls, compiler)
				} else {
					if match(tls, compiler, int32(TOKEN_RETURN)) != 0 {
						// Compile the return value.
						if peek(tls, compiler) == int32(TOKEN_LINE) {
							if (*Compiler)(unsafe.Pointer(compiler)).FisInitializer != 0 {
								v1 = int32(CODE_LOAD_LOCAL_0)
							} else {
								v1 = int32(CODE_NULL)
							}
							// If there's no expression after return, initializers should
							// return 'this' and regular methods should return null
							result = v1
							emitOp(tls, compiler, result)
						} else {
							if (*Compiler)(unsafe.Pointer(compiler)).FisInitializer != 0 {
								error1(tls, compiler, __ccgo_ts+2731, 0)
							}
							expression(tls, compiler)
						}
						emitOp(tls, compiler, int32(CODE_RETURN))
					} else {
						if match(tls, compiler, int32(TOKEN_WHILE)) != 0 {
							whileStatement(tls, compiler)
						} else {
							if match(tls, compiler, int32(TOKEN_LEFT_BRACE)) != 0 {
								// Block statement.
								pushScope(tls, compiler)
								if finishBlock(tls, compiler) != 0 {
									// Block was an expression, so discard it.
									emitOp(tls, compiler, int32(CODE_POP))
								}
								popScope(tls, compiler)
							} else {
								// Expression statement.
								expression(tls, compiler)
								emitOp(tls, compiler, int32(CODE_POP))
							}
						}
					}
				}
			}
		}
	}
}

// C documentation
//
//	// Creates a matching constructor method for an initializer with [signature]
//	// and [initializerSymbol].
//	//
//	// Construction is a two-stage process in Wren that involves two separate
//	// methods. There is a static method that allocates a new instance of the class.
//	// It then invokes an initializer method on the new instance, forwarding all of
//	// the constructor arguments to it.
//	//
//	// The allocator method always has a fixed implementation:
//	//
//	//     CODE_CONSTRUCT - Replace the class in slot 0 with a new instance of it.
//	//     CODE_CALL      - Invoke the initializer on the new instance.
//	//
//	// This creates that method and calls the initializer with [initializerSymbol].
func createConstructor(tls *libc.TLS, compiler uintptr, signature uintptr, initializerSymbol int32) {
	bp := tls.Alloc(8272)
	defer tls.Free(8272)
	var v1 int32
	var _ /* methodCompiler at bp+0 */ Compiler
	_ = v1
	initCompiler(tls, bp, (*Compiler)(unsafe.Pointer(compiler)).Fparser, compiler, uint8(true1))
	// Allocate the instance.
	if (*ClassInfo)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).FenclosingClass)).FisForeign != 0 {
		v1 = int32(CODE_FOREIGN_CONSTRUCT)
	} else {
		v1 = int32(CODE_CONSTRUCT)
	}
	emitOp(tls, bp, v1)
	// Run its initializer.
	emitShortArg(tls, bp, int32(CODE_CALL_0)+(*Signature)(unsafe.Pointer(signature)).Farity, initializerSymbol)
	// Return the instance.
	emitOp(tls, bp, int32(CODE_RETURN))
	endCompiler(tls, bp, __ccgo_ts+1225, 0)
}

// C documentation
//
//	// Loads the enclosing class onto the stack and then binds the function already
//	// on the stack as a method on that class.
func defineMethod(tls *libc.TLS, compiler uintptr, classVariable Variable, isStatic uint8, methodSymbol int32) {
	var instruction Code
	var v1 int32
	_, _ = instruction, v1
	// Load the class. We have to do this for each method because we can't
	// keep the class on top of the stack. If there are static fields, they
	// will be locals above the initial variable slot for the class on the
	// stack. To skip past those, we just load the class each time right before
	// defining a method.
	loadVariable(tls, compiler, classVariable)
	if isStatic != 0 {
		v1 = int32(CODE_METHOD_STATIC)
	} else {
		v1 = int32(CODE_METHOD_INSTANCE)
	}
	// Define the method.
	instruction = v1
	emitShortArg(tls, compiler, instruction, methodSymbol)
}

// C documentation
//
//	// Declares a method in the enclosing class with [signature].
//	//
//	// Reports an error if a method with that signature is already declared.
//	// Returns the symbol for the method.
func declareMethod(tls *libc.TLS, compiler uintptr, signature uintptr, name uintptr, length int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var classInfo, methods, staticPrefix, v1, v3 uintptr
	var i, symbol int32
	_, _, _, _, _, _, _ = classInfo, i, methods, staticPrefix, symbol, v1, v3
	symbol = signatureSymbol(tls, compiler, signature)
	// See if the class has already declared method with this signature.
	classInfo = (*Compiler)(unsafe.Pointer(compiler)).FenclosingClass
	if (*ClassInfo)(unsafe.Pointer(classInfo)).FinStatic != 0 {
		v1 = classInfo + 56
	} else {
		v1 = classInfo + 40
	}
	methods = v1
	i = 0
	for {
		if !(i < (*IntBuffer)(unsafe.Pointer(methods)).Fcount) {
			break
		}
		if *(*int32)(unsafe.Pointer((*IntBuffer)(unsafe.Pointer(methods)).Fdata + uintptr(i)*4)) == symbol {
			if (*ClassInfo)(unsafe.Pointer(classInfo)).FinStatic != 0 {
				v3 = __ccgo_ts + 2768
			} else {
				v3 = __ccgo_ts + 1225
			}
			staticPrefix = v3
			error1(tls, compiler, __ccgo_ts+2776, libc.VaList(bp+8, (*ClassInfo)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).FenclosingClass)).Fname+32, staticPrefix, name))
			break
		}
		goto _2
	_2:
		;
		i++
	}
	XwrenIntBufferWrite(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, methods, symbol)
	return symbol
}

func consumeLiteral(tls *libc.TLS, compiler uintptr, message uintptr) (r Value) {
	if match(tls, compiler, int32(TOKEN_FALSE)) != 0 {
		return libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	if match(tls, compiler, int32(TOKEN_TRUE)) != 0 {
		return libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	}
	if match(tls, compiler, int32(TOKEN_NUMBER)) != 0 {
		return (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Fvalue
	}
	if match(tls, compiler, int32(TOKEN_STRING)) != 0 {
		return (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Fvalue
	}
	if match(tls, compiler, int32(TOKEN_NAME)) != 0 {
		return (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Fvalue
	}
	error1(tls, compiler, message, 0)
	nextToken(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparser)
	return libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
}

func matchAttribute(tls *libc.TLS, compiler uintptr) (r uint8) {
	var ahead TokenType
	var group, key, key1, value, value1 Value
	var runtimeAccess uint8
	_, _, _, _, _, _, _ = ahead, group, key, key1, runtimeAccess, value, value1
	if match(tls, compiler, int32(TOKEN_HASH)) != 0 {
		(*Compiler)(unsafe.Pointer(compiler)).FnumAttributes++
		runtimeAccess = match(tls, compiler, int32(TOKEN_BANG))
		if match(tls, compiler, int32(TOKEN_NAME)) != 0 {
			group = (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Fvalue
			ahead = peek(tls, compiler)
			if ahead == int32(TOKEN_EQ) || ahead == int32(TOKEN_LINE) {
				key = group
				value = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
				if match(tls, compiler, int32(TOKEN_EQ)) != 0 {
					value = consumeLiteral(tls, compiler, __ccgo_ts+2818)
				}
				if runtimeAccess != 0 {
					addToAttributeGroup(tls, compiler, libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)), key, value)
				}
			} else {
				if match(tls, compiler, int32(TOKEN_LEFT_PAREN)) != 0 {
					ignoreNewlines(tls, compiler)
					if match(tls, compiler, int32(TOKEN_RIGHT_PAREN)) != 0 {
						error1(tls, compiler, __ccgo_ts+2891, 0)
					} else {
						for peek(tls, compiler) != int32(TOKEN_RIGHT_PAREN) {
							consume(tls, compiler, int32(TOKEN_NAME), __ccgo_ts+2944)
							key1 = (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Fvalue
							value1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
							if match(tls, compiler, int32(TOKEN_EQ)) != 0 {
								value1 = consumeLiteral(tls, compiler, __ccgo_ts+2818)
							}
							if runtimeAccess != 0 {
								addToAttributeGroup(tls, compiler, group, key1, value1)
							}
							ignoreNewlines(tls, compiler)
							if !(match(tls, compiler, int32(TOKEN_COMMA)) != 0) {
								break
							}
							ignoreNewlines(tls, compiler)
						}
						ignoreNewlines(tls, compiler)
						consume(tls, compiler, int32(TOKEN_RIGHT_PAREN), __ccgo_ts+2975)
					}
				} else {
					error1(tls, compiler, __ccgo_ts+3014, 0)
				}
			}
		} else {
			error1(tls, compiler, __ccgo_ts+3075, 0)
		}
		consumeLine(tls, compiler, __ccgo_ts+3115)
		return uint8(true1)
	}
	return uint8(false1)
}

// C documentation
//
//	// Compiles a method definition inside a class body.
//	//
//	// Returns `true` if it compiled successfully, or `false` if the method couldn't
//	// be parsed.
func method(tls *libc.TLS, compiler uintptr, classVariable Variable) (r uint8) {
	bp := tls.Alloc(8416)
	defer tls.Free(8416)
	var constructorSymbol, methodSymbol int32
	var isForeign, isStatic uint8
	var signatureFn SignatureFn
	var _ /* fullSignature at bp+8296 */ [102]uint8
	var _ /* length at bp+8400 */ int32
	var _ /* methodCompiler at bp+24 */ Compiler
	var _ /* signature at bp+0 */ Signature
	_, _, _, _, _ = constructorSymbol, isForeign, isStatic, methodSymbol, signatureFn
	// Parse any attributes before the method and store them
	if matchAttribute(tls, compiler) != 0 {
		return method(tls, compiler, classVariable)
	}
	// TODO: What about foreign constructors?
	isForeign = match(tls, compiler, int32(TOKEN_FOREIGN))
	isStatic = match(tls, compiler, int32(TOKEN_STATIC))
	(*ClassInfo)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).FenclosingClass)).FinStatic = isStatic
	signatureFn = Xrules[(*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fcurrent.Ftype1].Fmethod
	nextToken(tls, (*Compiler)(unsafe.Pointer(compiler)).Fparser)
	if signatureFn == libc.UintptrFromInt32(0) {
		error1(tls, compiler, __ccgo_ts+3147, 0)
		return uint8(false1)
	}
	// Build the method signature.
	*(*Signature)(unsafe.Pointer(bp)) = signatureFromToken(tls, compiler, int32(SIG_GETTER))
	(*ClassInfo)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).FenclosingClass)).Fsignature = bp
	initCompiler(tls, bp+24, (*Compiler)(unsafe.Pointer(compiler)).Fparser, compiler, uint8(true1))
	// Compile the method signature.
	(*(*func(*libc.TLS, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{signatureFn})))(tls, bp+24, bp)
	(*(*Compiler)(unsafe.Pointer(bp + 24))).FisInitializer = libc.BoolUint8((*(*Signature)(unsafe.Pointer(bp))).Ftype1 == int32(SIG_INITIALIZER))
	if isStatic != 0 && (*(*Signature)(unsafe.Pointer(bp))).Ftype1 == int32(SIG_INITIALIZER) {
		error1(tls, compiler, __ccgo_ts+3173, 0)
	}
	signatureToString(tls, bp, bp+8296, bp+8400)
	// Copy any attributes the compiler collected into the enclosing class
	copyMethodAttributes(tls, compiler, isForeign, isStatic, bp+8296, *(*int32)(unsafe.Pointer(bp + 8400)))
	// Check for duplicate methods. Doesn't matter that it's already been
	// defined, error will discard bytecode anyway.
	// Check if the method table already contains this symbol
	methodSymbol = declareMethod(tls, compiler, bp, bp+8296, *(*int32)(unsafe.Pointer(bp + 8400)))
	if isForeign != 0 {
		// Define a constant for the signature.
		emitConstant(tls, compiler, XwrenNewStringLength(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, bp+8296, libc.Uint64FromInt32(*(*int32)(unsafe.Pointer(bp + 8400)))))
		// We don't need the function we started compiling in the parameter list
		// any more.
		(*WrenVM)(unsafe.Pointer((*Parser)(unsafe.Pointer((*(*Compiler)(unsafe.Pointer(bp + 24))).Fparser)).Fvm)).Fcompiler = (*(*Compiler)(unsafe.Pointer(bp + 24))).Fparent
	} else {
		consume(tls, compiler, int32(TOKEN_LEFT_BRACE), __ccgo_ts+3205)
		finishBody(tls, bp+24)
		endCompiler(tls, bp+24, bp+8296, *(*int32)(unsafe.Pointer(bp + 8400)))
	}
	// Define the method. For a constructor, this defines the instance
	// initializer method.
	defineMethod(tls, compiler, classVariable, isStatic, methodSymbol)
	if (*(*Signature)(unsafe.Pointer(bp))).Ftype1 == int32(SIG_INITIALIZER) {
		// Also define a matching constructor method on the metaclass.
		(*(*Signature)(unsafe.Pointer(bp))).Ftype1 = int32(SIG_METHOD)
		constructorSymbol = signatureSymbol(tls, compiler, bp)
		createConstructor(tls, compiler, bp, methodSymbol)
		defineMethod(tls, compiler, classVariable, uint8(true1), constructorSymbol)
	}
	return uint8(true1)
}

// C documentation
//
//	// Compiles a class definition. Assumes the "class" token has already been
//	// consumed (along with a possibly preceding "foreign" token).
func classDefinition(tls *libc.TLS, compiler uintptr, isForeign uint8) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var className, v2 uintptr
	var classNameString Value
	var classVariable Variable
	var hasAttr uint8
	var numFieldsInstruction, v1 int32
	var _ /* classInfo at bp+0 */ ClassInfo
	_, _, _, _, _, _, _ = className, classNameString, classVariable, hasAttr, numFieldsInstruction, v1, v2
	if (*Compiler)(unsafe.Pointer(compiler)).FscopeDepth == -int32(1) {
		v1 = int32(SCOPE_MODULE)
	} else {
		v1 = int32(SCOPE_LOCAL)
	}
	classVariable.Fscope = v1
	classVariable.Findex = declareNamedVariable(tls, compiler)
	// Create shared class name value
	classNameString = XwrenNewStringLength(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Fstart, libc.Uint64FromInt32((*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Flength))
	// Create class name string to track method duplicates
	className = uintptr(classNameString & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// Make a string constant for the name.
	emitConstant(tls, compiler, classNameString)
	// Load the superclass (if there is one).
	if match(tls, compiler, int32(TOKEN_IS)) != 0 {
		parsePrecedence(tls, compiler, int32(PREC_CALL))
	} else {
		// Implicitly inherit from Object.
		loadCoreVariable(tls, compiler, __ccgo_ts+3238)
	}
	// Store a placeholder for the number of fields argument. We don't know the
	// count until we've compiled all the methods to see which fields are used.
	numFieldsInstruction = -int32(1)
	if isForeign != 0 {
		emitOp(tls, compiler, int32(CODE_FOREIGN_CLASS))
	} else {
		numFieldsInstruction = emitByteArg(tls, compiler, int32(CODE_CLASS), int32(255))
	}
	// Store it in its name.
	defineVariable(tls, compiler, classVariable.Findex)
	// Push a local variable scope. Static fields in a class body are hoisted out
	// into local variables declared in this scope. Methods that use them will
	// have upvalues referencing them.
	pushScope(tls, compiler)
	(*(*ClassInfo)(unsafe.Pointer(bp))).FisForeign = isForeign
	(*(*ClassInfo)(unsafe.Pointer(bp))).Fname = className
	// Allocate attribute maps if necessary.
	// A method will allocate the methods one if needed
	if (*ObjMap)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fattributes)).Fcount > uint32(0) {
		v2 = XwrenNewMap(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm)
	} else {
		v2 = libc.UintptrFromInt32(0)
	}
	(*(*ClassInfo)(unsafe.Pointer(bp))).FclassAttributes = v2
	(*(*ClassInfo)(unsafe.Pointer(bp))).FmethodAttributes = libc.UintptrFromInt32(0)
	// Copy any existing attributes into the class
	copyAttributes(tls, compiler, (*(*ClassInfo)(unsafe.Pointer(bp))).FclassAttributes)
	// Set up a symbol table for the class's fields. We'll initially compile
	// them to slots starting at zero. When the method is bound to the class, the
	// bytecode will be adjusted by [wrenBindMethod] to take inherited fields
	// into account.
	XwrenSymbolTableInit(tls, bp+24)
	// Set up symbol buffers to track duplicate static and instance methods.
	XwrenIntBufferInit(tls, bp+40)
	XwrenIntBufferInit(tls, bp+56)
	(*Compiler)(unsafe.Pointer(compiler)).FenclosingClass = bp
	// Compile the method definitions.
	consume(tls, compiler, int32(TOKEN_LEFT_BRACE), __ccgo_ts+3245)
	matchLine(tls, compiler)
	for !(match(tls, compiler, int32(TOKEN_RIGHT_BRACE)) != 0) {
		if !(method(tls, compiler, classVariable) != 0) {
			break
		}
		// Don't require a newline after the last definition.
		if match(tls, compiler, int32(TOKEN_RIGHT_BRACE)) != 0 {
			break
		}
		consumeLine(tls, compiler, __ccgo_ts+3281)
	}
	// If any attributes are present,
	// instantiate a ClassAttributes instance for the class
	// and send it over to CODE_END_CLASS
	hasAttr = libc.BoolUint8((*(*ClassInfo)(unsafe.Pointer(bp))).FclassAttributes != libc.UintptrFromInt32(0) || (*(*ClassInfo)(unsafe.Pointer(bp))).FmethodAttributes != libc.UintptrFromInt32(0))
	if hasAttr != 0 {
		emitClassAttributes(tls, compiler, bp)
		loadVariable(tls, compiler, classVariable)
		// At the moment, we don't have other uses for CODE_END_CLASS,
		// so we put it inside this condition. Later, we can always
		// emit it and use it as needed.
		emitOp(tls, compiler, int32(CODE_END_CLASS))
	}
	// Update the class with the number of fields.
	if !(isForeign != 0) {
		*(*uint8_t)(unsafe.Pointer((*ObjFn)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Ffn)).Fcode.Fdata + uintptr(numFieldsInstruction))) = libc.Uint8FromInt32((*(*ClassInfo)(unsafe.Pointer(bp))).Ffields.Fcount)
	}
	// Clear symbol tables for tracking field and method names.
	XwrenSymbolTableClear(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, bp+24)
	XwrenIntBufferClear(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, bp+40)
	XwrenIntBufferClear(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, bp+56)
	(*Compiler)(unsafe.Pointer(compiler)).FenclosingClass = libc.UintptrFromInt32(0)
	popScope(tls, compiler)
}

// C documentation
//
//	// Compiles an "import" statement.
//	//
//	// An import compiles to a series of instructions. Given:
//	//
//	//     import "foo" for Bar, Baz
//	//
//	// We compile a single IMPORT_MODULE "foo" instruction to load the module
//	// itself. When that finishes executing the imported module, it leaves the
//	// ObjModule in vm->lastModule. Then, for Bar and Baz, we:
//	//
//	// * Declare a variable in the current scope with that name.
//	// * Emit an IMPORT_VARIABLE instruction to load the variable's value from the
//	//   other module.
//	// * Compile the code to store that value in the variable in this scope.
func import1(tls *libc.TLS, compiler uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var moduleConstant, slot, sourceVariableConstant int32
	var _ /* sourceVariableToken at bp+0 */ Token
	_, _, _ = moduleConstant, slot, sourceVariableConstant
	ignoreNewlines(tls, compiler)
	consume(tls, compiler, int32(TOKEN_STRING), __ccgo_ts+3323)
	moduleConstant = addConstant(tls, compiler, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Fvalue)
	// Load the module.
	emitShortArg(tls, compiler, int32(CODE_IMPORT_MODULE), moduleConstant)
	// Discard the unused result value from calling the module body's closure.
	emitOp(tls, compiler, int32(CODE_POP))
	// The for clause is optional.
	if !(match(tls, compiler, int32(TOKEN_FOR)) != 0) {
		return
	}
	// Compile the comma-separated list of variables to import.
	for cond := true; cond; cond = match(tls, compiler, int32(TOKEN_COMMA)) != 0 {
		ignoreNewlines(tls, compiler)
		consume(tls, compiler, int32(TOKEN_NAME), __ccgo_ts+958)
		// We need to hold onto the source variable,
		// in order to reference it in the import later
		*(*Token)(unsafe.Pointer(bp)) = (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious
		// Define a string constant for the original variable name.
		sourceVariableConstant = addConstant(tls, compiler, XwrenNewStringLength(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, (*(*Token)(unsafe.Pointer(bp))).Fstart, libc.Uint64FromInt32((*(*Token)(unsafe.Pointer(bp))).Flength)))
		// Store the symbol we care about for the variable
		slot = -int32(1)
		if match(tls, compiler, int32(TOKEN_AS)) != 0 {
			//import "module" for Source as Dest
			//Use 'Dest' as the name by declaring a new variable for it.
			//This parses a name after the 'as' and defines it.
			slot = declareNamedVariable(tls, compiler)
		} else {
			//import "module" for Source
			//Uses 'Source' as the name directly
			slot = declareVariable(tls, compiler, bp)
		}
		// Load the variable from the other module.
		emitShortArg(tls, compiler, int32(CODE_IMPORT_VARIABLE), sourceVariableConstant)
		// Store the result in the variable here.
		defineVariable(tls, compiler, slot)
	}
}

// C documentation
//
//	// Compiles a "var" variable definition statement.
func variableDefinition(tls *libc.TLS, compiler uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var symbol int32
	var _ /* nameToken at bp+0 */ Token
	_ = symbol
	// Grab its name, but don't declare it yet. A (local) variable shouldn't be
	// in scope in its own initializer.
	consume(tls, compiler, int32(TOKEN_NAME), __ccgo_ts+958)
	*(*Token)(unsafe.Pointer(bp)) = (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious
	// Compile the initializer.
	if match(tls, compiler, int32(TOKEN_EQ)) != 0 {
		ignoreNewlines(tls, compiler)
		expression(tls, compiler)
	} else {
		// Default initialize it to null.
		null(tls, compiler, uint8(false1))
	}
	// Now put it in scope.
	symbol = declareVariable(tls, compiler, bp)
	defineVariable(tls, compiler, symbol)
}

// C documentation
//
//	// Compiles a "definition". These are the statements that bind new variables.
//	// They can only appear at the top level of a block and are prohibited in places
//	// like the non-curly body of an if or while.
func definition(tls *libc.TLS, compiler uintptr) {
	if matchAttribute(tls, compiler) != 0 {
		definition(tls, compiler)
		return
	}
	if match(tls, compiler, int32(TOKEN_CLASS)) != 0 {
		classDefinition(tls, compiler, uint8(false1))
		return
	} else {
		if match(tls, compiler, int32(TOKEN_FOREIGN)) != 0 {
			consume(tls, compiler, int32(TOKEN_CLASS), __ccgo_ts+3355)
			classDefinition(tls, compiler, uint8(true1))
			return
		}
	}
	disallowAttributes(tls, compiler)
	if match(tls, compiler, int32(TOKEN_IMPORT)) != 0 {
		import1(tls, compiler)
	} else {
		if match(tls, compiler, int32(TOKEN_VAR)) != 0 {
			variableDefinition(tls, compiler)
		} else {
			statement(tls, compiler)
		}
	}
}

func XwrenCompile(tls *libc.TLS, vm uintptr, module uintptr, source uintptr, isExpression uint8, printErrors uint8) (r uintptr) {
	bp := tls.Alloc(8464)
	defer tls.Free(8464)
	var i, numExistingVariables int32
	var _ /* compiler at bp+184 */ Compiler
	var _ /* parser at bp+0 */ Parser
	_, _ = i, numExistingVariables
	// Skip the UTF-8 BOM if there is one.
	if libc.Xstrncmp(tls, source, __ccgo_ts+3387, uint64(3)) == 0 {
		source += uintptr(3)
	}
	(*(*Parser)(unsafe.Pointer(bp))).Fvm = vm
	(*(*Parser)(unsafe.Pointer(bp))).Fmodule = module
	(*(*Parser)(unsafe.Pointer(bp))).Fsource = source
	(*(*Parser)(unsafe.Pointer(bp))).FtokenStart = source
	(*(*Parser)(unsafe.Pointer(bp))).FcurrentChar = source
	(*(*Parser)(unsafe.Pointer(bp))).FcurrentLine = int32(1)
	(*(*Parser)(unsafe.Pointer(bp))).FnumParens = 0
	// Zero-init the current token. This will get copied to previous when
	// nextToken() is called below.
	(*(*Parser)(unsafe.Pointer(bp))).Fnext.Ftype1 = int32(TOKEN_ERROR)
	(*(*Parser)(unsafe.Pointer(bp))).Fnext.Fstart = source
	(*(*Parser)(unsafe.Pointer(bp))).Fnext.Flength = 0
	(*(*Parser)(unsafe.Pointer(bp))).Fnext.Fline = 0
	(*(*Parser)(unsafe.Pointer(bp))).Fnext.Fvalue = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED))
	(*(*Parser)(unsafe.Pointer(bp))).FprintErrors = printErrors
	(*(*Parser)(unsafe.Pointer(bp))).FhasError = uint8(false1)
	// Read the first token into next
	nextToken(tls, bp)
	// Copy next -> current
	nextToken(tls, bp)
	numExistingVariables = (*ObjModule)(unsafe.Pointer(module)).Fvariables.Fcount
	initCompiler(tls, bp+184, bp, libc.UintptrFromInt32(0), uint8(false1))
	ignoreNewlines(tls, bp+184)
	if isExpression != 0 {
		expression(tls, bp+184)
		consume(tls, bp+184, int32(TOKEN_EOF), __ccgo_ts+3391)
	} else {
		for !(match(tls, bp+184, int32(TOKEN_EOF)) != 0) {
			definition(tls, bp+184)
			// If there is no newline, it must be the end of file on the same line.
			if !(matchLine(tls, bp+184) != 0) {
				consume(tls, bp+184, int32(TOKEN_EOF), __ccgo_ts+3417)
				break
			}
		}
		emitOp(tls, bp+184, int32(CODE_END_MODULE))
	}
	emitOp(tls, bp+184, int32(CODE_RETURN))
	// See if there are any implicitly declared module-level variables that never
	// got an explicit definition. They will have values that are numbers
	// indicating the line where the variable was first used.
	i = numExistingVariables
	for {
		if !(i < (*ObjModule)(unsafe.Pointer((*(*Parser)(unsafe.Pointer(bp))).Fmodule)).Fvariables.Fcount) {
			break
		}
		if *(*Value)(unsafe.Pointer((*ObjModule)(unsafe.Pointer((*(*Parser)(unsafe.Pointer(bp))).Fmodule)).Fvariables.Fdata + uintptr(i)*8))&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
			// Synthesize a token for the original use site.
			(*(*Parser)(unsafe.Pointer(bp))).Fprevious.Ftype1 = int32(TOKEN_NAME)
			(*(*Parser)(unsafe.Pointer(bp))).Fprevious.Fstart = *(*uintptr)(unsafe.Pointer((*ObjModule)(unsafe.Pointer((*(*Parser)(unsafe.Pointer(bp))).Fmodule)).FvariableNames.Fdata + uintptr(i)*8)) + 32
			(*(*Parser)(unsafe.Pointer(bp))).Fprevious.Flength = libc.Int32FromUint32((*ObjString)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*ObjModule)(unsafe.Pointer((*(*Parser)(unsafe.Pointer(bp))).Fmodule)).FvariableNames.Fdata + uintptr(i)*8)))).Flength)
			(*(*Parser)(unsafe.Pointer(bp))).Fprevious.Fline = int32(wrenValueToNum(tls, *(*Value)(unsafe.Pointer((*ObjModule)(unsafe.Pointer((*(*Parser)(unsafe.Pointer(bp))).Fmodule)).Fvariables.Fdata + uintptr(i)*8))))
			error1(tls, bp+184, __ccgo_ts+3437, 0)
		}
		goto _1
	_1:
		;
		i++
	}
	return endCompiler(tls, bp+184, __ccgo_ts+3471, int32(8))
}

func XwrenBindMethodCode(tls *libc.TLS, classObj uintptr, fn uintptr) {
	var constant, constant1, ip int32
	var instruction Code
	var p2 uintptr
	_, _, _, _, _ = constant, constant1, instruction, ip, p2
	ip = 0
	for {
		instruction = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fcode.Fdata + uintptr(ip))))
		switch instruction {
		case int32(CODE_LOAD_FIELD):
			fallthrough
		case int32(CODE_STORE_FIELD):
			fallthrough
		case int32(CODE_LOAD_FIELD_THIS):
			fallthrough
		case int32(CODE_STORE_FIELD_THIS):
			// Shift this class's fields down past the inherited ones. We don't
			// check for overflow here because we'll see if the number of fields
			// overflows when the subclass is created.
			p2 = (*ObjFn)(unsafe.Pointer(fn)).Fcode.Fdata + uintptr(ip+int32(1))
			*(*uint8_t)(unsafe.Pointer(p2)) = uint8_t(int32(*(*uint8_t)(unsafe.Pointer(p2))) + (*ObjClass)(unsafe.Pointer((*ObjClass)(unsafe.Pointer(classObj)).Fsuperclass)).FnumFields)
		case int32(CODE_SUPER_0):
			fallthrough
		case int32(CODE_SUPER_1):
			fallthrough
		case int32(CODE_SUPER_2):
			fallthrough
		case int32(CODE_SUPER_3):
			fallthrough
		case int32(CODE_SUPER_4):
			fallthrough
		case int32(CODE_SUPER_5):
			fallthrough
		case int32(CODE_SUPER_6):
			fallthrough
		case int32(CODE_SUPER_7):
			fallthrough
		case int32(CODE_SUPER_8):
			fallthrough
		case int32(CODE_SUPER_9):
			fallthrough
		case int32(CODE_SUPER_10):
			fallthrough
		case int32(CODE_SUPER_11):
			fallthrough
		case int32(CODE_SUPER_12):
			fallthrough
		case int32(CODE_SUPER_13):
			fallthrough
		case int32(CODE_SUPER_14):
			fallthrough
		case int32(CODE_SUPER_15):
			fallthrough
		case int32(CODE_SUPER_16):
			// Fill in the constant slot with a reference to the superclass.
			constant = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fcode.Fdata + uintptr(ip+int32(3)))))<<int32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fcode.Fdata + uintptr(ip+int32(4)))))
			*(*Value)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fconstants.Fdata + uintptr(constant)*8)) = wrenObjectToValue(tls, (*ObjClass)(unsafe.Pointer(classObj)).Fsuperclass)
		case int32(CODE_CLOSURE):
			// Bind the nested closure too.
			constant1 = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fcode.Fdata + uintptr(ip+int32(1)))))<<int32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fcode.Fdata + uintptr(ip+int32(2)))))
			XwrenBindMethodCode(tls, classObj, uintptr(*(*Value)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fconstants.Fdata + uintptr(constant1)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
		case int32(CODE_END):
			return
		default:
			// Other instructions are unaffected, so just skip over them.
			break
		}
		ip += int32(1) + getByteCountForArguments(tls, (*ObjFn)(unsafe.Pointer(fn)).Fcode.Fdata, (*ObjFn)(unsafe.Pointer(fn)).Fconstants.Fdata, ip)
		goto _1
	_1:
	}
}

func XwrenMarkCompiler(tls *libc.TLS, vm uintptr, compiler uintptr) {
	XwrenGrayValue(tls, vm, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fcurrent.Fvalue)
	XwrenGrayValue(tls, vm, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fprevious.Fvalue)
	XwrenGrayValue(tls, vm, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fnext.Fvalue)
	// Walk up the parent chain to mark the outer compilers too. The VM only
	// tracks the innermost one.
	for cond := true; cond; cond = compiler != libc.UintptrFromInt32(0) {
		XwrenGrayObj(tls, vm, (*Compiler)(unsafe.Pointer(compiler)).Ffn)
		XwrenGrayObj(tls, vm, (*Compiler)(unsafe.Pointer(compiler)).Fconstants)
		XwrenGrayObj(tls, vm, (*Compiler)(unsafe.Pointer(compiler)).Fattributes)
		if (*Compiler)(unsafe.Pointer(compiler)).FenclosingClass != libc.UintptrFromInt32(0) {
			XwrenBlackenSymbolTable(tls, vm, (*Compiler)(unsafe.Pointer(compiler)).FenclosingClass+24)
			if (*ClassInfo)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).FenclosingClass)).FmethodAttributes != libc.UintptrFromInt32(0) {
				XwrenGrayObj(tls, vm, (*ClassInfo)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).FenclosingClass)).FmethodAttributes)
			}
			if (*ClassInfo)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).FenclosingClass)).FclassAttributes != libc.UintptrFromInt32(0) {
				XwrenGrayObj(tls, vm, (*ClassInfo)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).FenclosingClass)).FclassAttributes)
			}
		}
		compiler = (*Compiler)(unsafe.Pointer(compiler)).Fparent
	}
}

// Helpers for Attributes

// C documentation
//
//	// Throw an error if any attributes were found preceding,
//	// and clear the attributes so the error doesn't keep happening.
func disallowAttributes(tls *libc.TLS, compiler uintptr) {
	if (*Compiler)(unsafe.Pointer(compiler)).FnumAttributes > 0 {
		error1(tls, compiler, __ccgo_ts+3480, 0)
		XwrenMapClear(tls, (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm, (*Compiler)(unsafe.Pointer(compiler)).Fattributes)
		(*Compiler)(unsafe.Pointer(compiler)).FnumAttributes = 0
	}
}

// C documentation
//
//	// Add an attribute to a given group in the compiler attribues map
func addToAttributeGroup(tls *libc.TLS, compiler uintptr, group Value, key Value, value Value) {
	var groupMap, keyItems, vm uintptr
	var groupMapValue, keyItemsValue Value
	_, _, _, _, _ = groupMap, groupMapValue, keyItems, keyItemsValue, vm
	vm = (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm
	if group&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPushRoot(tls, vm, uintptr(group & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	}
	if key&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPushRoot(tls, vm, uintptr(key & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	}
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPushRoot(tls, vm, uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	}
	groupMapValue = XwrenMapGet(tls, (*Compiler)(unsafe.Pointer(compiler)).Fattributes, group)
	if groupMapValue == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED)) {
		groupMapValue = wrenObjectToValue(tls, XwrenNewMap(tls, vm))
		XwrenMapSet(tls, vm, (*Compiler)(unsafe.Pointer(compiler)).Fattributes, group, groupMapValue)
	}
	//we store them as a map per so we can maintain duplicate keys
	//group = { key:[value, ...], }
	groupMap = uintptr(groupMapValue & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	//var keyItems = group[key]
	//if(!keyItems) keyItems = group[key] = []
	keyItemsValue = XwrenMapGet(tls, groupMap, key)
	if keyItemsValue == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED)) {
		keyItemsValue = wrenObjectToValue(tls, XwrenNewList(tls, vm, uint32(0)))
		XwrenMapSet(tls, vm, groupMap, key, keyItemsValue)
	}
	//keyItems.add(value)
	keyItems = uintptr(keyItemsValue & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	XwrenValueBufferWrite(tls, vm, keyItems+24, value)
	if group&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPopRoot(tls, vm)
	}
	if key&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPopRoot(tls, vm)
	}
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPopRoot(tls, vm)
	}
}

// C documentation
//
//	// Emit the attributes in the give map onto the stack
func emitAttributes(tls *libc.TLS, compiler uintptr, attributes uintptr) {
	var groupEntry, groupItems, itemEntry, items uintptr
	var groupIdx, itemIdx uint32_t
	var itemIdx1 int32
	_, _, _, _, _, _, _ = groupEntry, groupIdx, groupItems, itemEntry, itemIdx, itemIdx1, items
	// Instantiate a new map for the attributes
	loadCoreVariable(tls, compiler, __ccgo_ts+1417)
	callMethod(tls, compiler, 0, __ccgo_ts+1367, int32(5))
	// The attributes are stored as group = { key:[value, value, ...] }
	// so our first level is the group map
	groupIdx = uint32(0)
	for {
		if !(groupIdx < (*ObjMap)(unsafe.Pointer(attributes)).Fcapacity) {
			break
		}
		groupEntry = (*ObjMap)(unsafe.Pointer(attributes)).Fentries + uintptr(groupIdx)*16
		if (*MapEntry)(unsafe.Pointer(groupEntry)).Fkey == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED)) {
			goto _1
		}
		//group key
		emitConstant(tls, compiler, (*MapEntry)(unsafe.Pointer(groupEntry)).Fkey)
		//group value is gonna be a map
		loadCoreVariable(tls, compiler, __ccgo_ts+1417)
		callMethod(tls, compiler, 0, __ccgo_ts+1367, int32(5))
		groupItems = uintptr((*MapEntry)(unsafe.Pointer(groupEntry)).Fvalue & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
		itemIdx = uint32(0)
		for {
			if !(itemIdx < (*ObjMap)(unsafe.Pointer(groupItems)).Fcapacity) {
				break
			}
			itemEntry = (*ObjMap)(unsafe.Pointer(groupItems)).Fentries + uintptr(itemIdx)*16
			if (*MapEntry)(unsafe.Pointer(itemEntry)).Fkey == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED)) {
				goto _2
			}
			emitConstant(tls, compiler, (*MapEntry)(unsafe.Pointer(itemEntry)).Fkey)
			// Attribute key value, key = []
			loadCoreVariable(tls, compiler, __ccgo_ts+1362)
			callMethod(tls, compiler, 0, __ccgo_ts+1367, int32(5))
			// Add the items to the key list
			items = uintptr((*MapEntry)(unsafe.Pointer(itemEntry)).Fvalue & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
			itemIdx1 = 0
			for {
				if !(itemIdx1 < (*ObjList)(unsafe.Pointer(items)).Felements.Fcount) {
					break
				}
				emitConstant(tls, compiler, *(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(items)).Felements.Fdata + uintptr(itemIdx1)*8)))
				callMethod(tls, compiler, int32(1), __ccgo_ts+1373, int32(11))
				goto _3
			_3:
				;
				itemIdx1++
			}
			// Add the list to the map
			callMethod(tls, compiler, int32(2), __ccgo_ts+1447, int32(13))
			goto _2
		_2:
			;
			itemIdx++
		}
		// Add the key/value to the map
		callMethod(tls, compiler, int32(2), __ccgo_ts+1447, int32(13))
		goto _1
	_1:
		;
		groupIdx++
	}
}

// C documentation
//
//	// Methods are stored as method <-> attributes, so we have to have
//	// an indirection to resolve for methods
func emitAttributeMethods(tls *libc.TLS, compiler uintptr, attributes uintptr) {
	var attributeMap, methodEntry uintptr
	var methodIdx uint32_t
	_, _, _ = attributeMap, methodEntry, methodIdx
	// Instantiate a new map for the attributes
	loadCoreVariable(tls, compiler, __ccgo_ts+1417)
	callMethod(tls, compiler, 0, __ccgo_ts+1367, int32(5))
	methodIdx = uint32(0)
	for {
		if !(methodIdx < (*ObjMap)(unsafe.Pointer(attributes)).Fcapacity) {
			break
		}
		methodEntry = (*ObjMap)(unsafe.Pointer(attributes)).Fentries + uintptr(methodIdx)*16
		if (*MapEntry)(unsafe.Pointer(methodEntry)).Fkey == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED)) {
			goto _1
		}
		emitConstant(tls, compiler, (*MapEntry)(unsafe.Pointer(methodEntry)).Fkey)
		attributeMap = uintptr((*MapEntry)(unsafe.Pointer(methodEntry)).Fvalue & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
		emitAttributes(tls, compiler, attributeMap)
		callMethod(tls, compiler, int32(2), __ccgo_ts+1447, int32(13))
		goto _1
	_1:
		;
		methodIdx++
	}
}

// C documentation
//
//	// Emit the final ClassAttributes that exists at runtime
func emitClassAttributes(tls *libc.TLS, compiler uintptr, classInfo uintptr) {
	loadCoreVariable(tls, compiler, __ccgo_ts+3537)
	if (*ClassInfo)(unsafe.Pointer(classInfo)).FclassAttributes != 0 {
		emitAttributes(tls, compiler, (*ClassInfo)(unsafe.Pointer(classInfo)).FclassAttributes)
	} else {
		null(tls, compiler, uint8(false1))
	}
	if (*ClassInfo)(unsafe.Pointer(classInfo)).FmethodAttributes != 0 {
		emitAttributeMethods(tls, compiler, (*ClassInfo)(unsafe.Pointer(classInfo)).FmethodAttributes)
	} else {
		null(tls, compiler, uint8(false1))
	}
	callMethod(tls, compiler, int32(2), __ccgo_ts+3553, int32(8))
}

// C documentation
//
//	// Copy the current attributes stored in the compiler into a destination map
//	// This also resets the counter, since the intent is to consume the attributes
func copyAttributes(tls *libc.TLS, compiler uintptr, into uintptr) {
	var attrEntry, vm uintptr
	var attrIdx uint32_t
	_, _, _ = attrEntry, attrIdx, vm
	(*Compiler)(unsafe.Pointer(compiler)).FnumAttributes = 0
	if (*ObjMap)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fattributes)).Fcount == uint32(0) {
		return
	}
	if into == libc.UintptrFromInt32(0) {
		return
	}
	vm = (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm
	// Note we copy the actual values as is since we'll take ownership
	// and clear the original map
	attrIdx = uint32(0)
	for {
		if !(attrIdx < (*ObjMap)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fattributes)).Fcapacity) {
			break
		}
		attrEntry = (*ObjMap)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fattributes)).Fentries + uintptr(attrIdx)*16
		if (*MapEntry)(unsafe.Pointer(attrEntry)).Fkey == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED)) {
			goto _1
		}
		XwrenMapSet(tls, vm, into, (*MapEntry)(unsafe.Pointer(attrEntry)).Fkey, (*MapEntry)(unsafe.Pointer(attrEntry)).Fvalue)
		goto _1
	_1:
		;
		attrIdx++
	}
	XwrenMapClear(tls, vm, (*Compiler)(unsafe.Pointer(compiler)).Fattributes)
}

// C documentation
//
//	// Copy the current attributes stored in the compiler into the method specific
//	// attributes for the current enclosingClass.
//	// This also resets the counter, since the intent is to consume the attributes
func copyMethodAttributes(tls *libc.TLS, compiler uintptr, isForeign uint8, isStatic uint8, fullSignature uintptr, length int32_t) {
	bp := tls.Alloc(160)
	defer tls.Free(160)
	var foreignPrefix, methodAttr, staticPrefix, vm, v1, v2 uintptr
	var fullLength int32_t
	var key Value
	var _ /* fullSignatureWithPrefix at bp+0 */ [117]uint8
	_, _, _, _, _, _, _, _ = foreignPrefix, fullLength, key, methodAttr, staticPrefix, vm, v1, v2
	(*Compiler)(unsafe.Pointer(compiler)).FnumAttributes = 0
	if (*ObjMap)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fattributes)).Fcount == uint32(0) {
		return
	}
	vm = (*Parser)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).Fparser)).Fvm
	// Make a map for this method to copy into
	methodAttr = XwrenNewMap(tls, vm)
	XwrenPushRoot(tls, vm, methodAttr)
	copyAttributes(tls, compiler, methodAttr)
	// Include 'foreign static ' in front as needed
	fullLength = length
	if isForeign != 0 {
		fullLength += int32(8)
	}
	if isStatic != 0 {
		fullLength += int32(7)
	}
	if isForeign != 0 {
		v1 = __ccgo_ts + 3562
	} else {
		v1 = __ccgo_ts + 1225
	}
	foreignPrefix = v1
	if isStatic != 0 {
		v2 = __ccgo_ts + 2768
	} else {
		v2 = __ccgo_ts + 1225
	}
	staticPrefix = v2
	libc.Xsprintf(tls, bp, __ccgo_ts+3571, libc.VaList(bp+128, foreignPrefix, staticPrefix, length, fullSignature))
	(*(*[117]uint8)(unsafe.Pointer(bp)))[fullLength] = uint8('\000')
	if (*ClassInfo)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).FenclosingClass)).FmethodAttributes == libc.UintptrFromInt32(0) {
		(*ClassInfo)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).FenclosingClass)).FmethodAttributes = XwrenNewMap(tls, vm)
	}
	// Store the method attributes in the class map
	key = XwrenNewStringLength(tls, vm, bp, libc.Uint64FromInt32(fullLength))
	XwrenMapSet(tls, vm, (*ClassInfo)(unsafe.Pointer((*Compiler)(unsafe.Pointer(compiler)).FenclosingClass)).FmethodAttributes, key, wrenObjectToValue(tls, methodAttr))
	XwrenPopRoot(tls, vm)
}

const CLOCKS_PER_SEC = 1000000
const CLOCK_BOOTTIME = 7
const CLOCK_BOOTTIME_ALARM = 9
const CLOCK_MONOTONIC = 1
const CLOCK_MONOTONIC_COARSE = 6
const CLOCK_MONOTONIC_RAW = 4
const CLOCK_PROCESS_CPUTIME_ID = 2
const CLOCK_REALTIME = 0
const CLOCK_REALTIME_ALARM = 8
const CLOCK_REALTIME_COARSE = 5
const CLOCK_SGI_CYCLE = 10
const CLOCK_TAI = 11
const CLOCK_THREAD_CPUTIME_ID = 3
const DBL_DECIMAL_DIG = 17
const DBL_DIG = 15
const DBL_EPSILON = 2.22044604925031308085e-16
const DBL_HAS_SUBNORM = 1
const DBL_MANT_DIG = 53
const DBL_MAX = 1.7976931348623157e+308
const DBL_MAX_10_EXP = 308
const DBL_MAX_EXP = 1024
const DBL_MIN = 2.2250738585072014e-308
const DBL_TRUE_MIN = 4.94065645841246544177e-324
const DECIMAL_DIG = 17
const FLT_DECIMAL_DIG = 9
const FLT_DIG = 6
const FLT_EPSILON = 1.1920928955078125e-07
const FLT_EVAL_METHOD = 0
const FLT_HAS_SUBNORM = 1
const FLT_MANT_DIG = 24
const FLT_MAX = 3.40282346638528859812e+38
const FLT_MAX_10_EXP = 38
const FLT_MAX_EXP = 128
const FLT_MIN = 1.17549435082228750797e-38
const FLT_RADIX = 2
const FLT_TRUE_MIN = 1.40129846432481707092e-45
const LDBL_DECIMAL_DIG = "DECIMAL_DIG"
const LDBL_DIG = 15
const LDBL_EPSILON = 2.22044604925031308085e-16
const LDBL_HAS_SUBNORM = 1
const LDBL_MANT_DIG = 53
const LDBL_MAX = 1.79769313486231570815e+308
const LDBL_MAX_10_EXP = 308
const LDBL_MAX_EXP = 1024
const LDBL_MIN = 2.22507385850720138309e-308
const LDBL_TRUE_MIN = 4.94065645841246544177e-324
const TIMER_ABSTIME = 1
const TIME_UTC = 1
const UINT32_MAX1 = 4294967295
const __tm_gmtoff = "tm_gmtoff"
const __tm_zone = "tm_zone"

func __isspace(tls *libc.TLS, _c int32) (r int32) {
	return libc.BoolInt32(_c == int32(' ') || libc.Uint32FromInt32(_c)-uint32('\t') < uint32(5))
}

func __FLOAT_BITS1(tls *libc.TLS, __f float32) (r uint32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint32
		F__f float32
	}
	*(*float32)(unsafe.Pointer(bp)) = __f
	return *(*uint32)(unsafe.Pointer(bp))
}

func __DOUBLE_BITS1(tls *libc.TLS, __f float64) (r uint64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint64
		F__f float64
	}
	*(*float64)(unsafe.Pointer(bp)) = __f
	return *(*uint64)(unsafe.Pointer(bp))
}

func __islessf1(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS1(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS1(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __isless1(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS1(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS1(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessl1(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS1(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS1(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessequalf1(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS1(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS1(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequal1(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS1(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS1(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequall1(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS1(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS1(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessgreaterf1(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS1(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS1(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreater1(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS1(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS1(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreaterl1(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS1(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS1(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __isgreaterf1(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS1(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS1(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreater1(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS1(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS1(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterl1(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS1(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS1(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterequalf1(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS1(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS1(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequal1(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS1(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS1(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequall1(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS1(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS1(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

type time_t = int64

type timer_t = uintptr

type clockid_t = int32

type clock_t = int64

type timespec = struct {
	Ftv_sec  time_t
	Ftv_nsec int64
}

type pid_t = int32

type tm = struct {
	Ftm_sec    int32
	Ftm_min    int32
	Ftm_hour   int32
	Ftm_mday   int32
	Ftm_mon    int32
	Ftm_year   int32
	Ftm_wday   int32
	Ftm_yday   int32
	Ftm_isdst  int32
	Ftm_gmtoff int64
	Ftm_zone   uintptr
}

type itimerspec = struct {
	Fit_interval timespec
	Fit_value    timespec
}

func wrenDoubleFromBits1(tls *libc.TLS, bits uint64_t) (r float64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*uint64_t)(unsafe.Pointer(bp)) = bits
	return *(*float64)(unsafe.Pointer(bp))
}

func wrenDoubleToBits1(tls *libc.TLS, num float64) (r uint64_t) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*float64)(unsafe.Pointer(bp)) = num
	return *(*uint64_t)(unsafe.Pointer(bp))
}

func wrenAppendCallFrame1(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, stackStart uintptr) {
	var frame, v2 uintptr
	var v1 int32
	_, _, _ = frame, v1, v2
	v2 = fiber + 56
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2))++
	frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr(v1)*24
	(*CallFrame)(unsafe.Pointer(frame)).FstackStart = stackStart
	(*CallFrame)(unsafe.Pointer(frame)).Fclosure = closure
	(*CallFrame)(unsafe.Pointer(frame)).Fip = (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).Fcode.Fdata
}

func wrenHasError1(tls *libc.TLS, fiber uintptr) (r uint8) {
	return libc.BoolUint8(!((*ObjFiber)(unsafe.Pointer(fiber)).Ferror1 == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))))
}

func wrenStringEqualsCString1(tls *libc.TLS, a uintptr, b uintptr, length size_t) (r uint8) {
	return libc.BoolUint8(uint64((*ObjString)(unsafe.Pointer(a)).Flength) == length && libc.Xmemcmp(tls, a+32, b, length) == 0)
}

func wrenValuesSame1(tls *libc.TLS, a Value, b Value) (r uint8) {
	return libc.BoolUint8(a == b)
}

func wrenIsBool1(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)))
}

func wrenIsObjType1(tls *libc.TLS, value Value, type1 ObjType) (r uint8) {
	return libc.BoolUint8(value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) && (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Ftype1 == type1)
}

func wrenObjectToValue1(tls *libc.TLS, obj uintptr) (r Value) {
	return libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000) | uint64(obj)
}

func wrenValueToNum1(tls *libc.TLS, value Value) (r float64) {
	return wrenDoubleFromBits1(tls, value)
}

func wrenNumToValue1(tls *libc.TLS, num float64) (r Value) {
	return wrenDoubleToBits1(tls, num)
}

func wrenMapIsValidKey1(tls *libc.TLS, arg Value) (r uint8) {
	return libc.BoolUint8(wrenIsBool1(tls, arg) != 0 || wrenIsObjType1(tls, arg, int32(OBJ_CLASS)) != 0 || arg == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) || arg&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) || wrenIsObjType1(tls, arg, int32(OBJ_RANGE)) != 0 || wrenIsObjType1(tls, arg, int32(OBJ_STRING)) != 0)
}

func wrenCallFunction1(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, numArgs int32) {
	var max, needed, stackSize int32
	_, _, _ = max, needed, stackSize
	if (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames+int32(1) > (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity {
		max = (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity * int32(2)
		(*ObjFiber)(unsafe.Pointer(fiber)).Fframes = XwrenReallocate(tls, vm, (*ObjFiber)(unsafe.Pointer(fiber)).Fframes, uint64(24)*libc.Uint64FromInt32((*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity), uint64(24)*libc.Uint64FromInt32(max))
		(*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity = max
	}
	stackSize = int32((int64((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop) - int64((*ObjFiber)(unsafe.Pointer(fiber)).Fstack)) / 8)
	needed = stackSize + (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).FmaxSlots
	XwrenEnsureStack(tls, vm, fiber, needed)
	wrenAppendCallFrame1(tls, vm, fiber, closure, (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop-uintptr(numArgs)*8)
}

func wrenGetClassInline1(tls *libc.TLS, vm uintptr, value Value) (r uintptr) {
	if value&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	}
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		return (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).FclassObj
	}
	switch libc.Int32FromUint64(value & libc.Uint64FromInt32(libc.Int32FromInt32(MASK_TAG))) {
	case int32(TAG_FALSE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case TAG_NAN:
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	case int32(TAG_NULL):
		return (*WrenVM)(unsafe.Pointer(vm)).FnullClass
	case int32(TAG_TRUE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case int32(TAG_UNDEFINED):
		libc.X__builtin_unreachable(tls)
	}
	libc.X__builtin_unreachable(tls)
	return libc.UintptrFromInt32(0)
}

func wrenIsLocalName1(tls *libc.TLS, name uintptr) (r uint8) {
	return libc.BoolUint8(libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) >= int32('a') && libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) <= int32('z'))
}

func wrenIsFalsyValue1(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)))
}

// C documentation
//
//	// Generated automatically from src/vm/wren_core.wren. Do not edit.
var coreModuleSource = __ccgo_ts + 3580

func prim_bool_not(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var v1 uint64
	_ = v1
	if !(*(*Value)(unsafe.Pointer(args)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))) {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_bool_toString(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	if *(*Value)(unsafe.Pointer(args)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE)) {
		*(*Value)(unsafe.Pointer(args)) = XwrenNewStringLength(tls, vm, __ccgo_ts+295, libc.Uint64FromInt64(5)-libc.Uint64FromInt32(1))
		return uint8(true1)
	} else {
		*(*Value)(unsafe.Pointer(args)) = XwrenNewStringLength(tls, vm, __ccgo_ts+236, libc.Uint64FromInt64(6)-libc.Uint64FromInt32(1))
		return uint8(true1)
	}
	return r
}

func prim_class_name(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenObjectToValue1(tls, (*ObjClass)(unsafe.Pointer(uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Fname)
	return uint8(true1)
	return r
}

func prim_class_supertype(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var classObj uintptr
	_ = classObj
	classObj = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// Object has no superclass.
	if (*ObjClass)(unsafe.Pointer(classObj)).Fsuperclass == libc.UintptrFromInt32(0) {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
		return uint8(true1)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenObjectToValue1(tls, (*ObjClass)(unsafe.Pointer(classObj)).Fsuperclass)
	return uint8(true1)
	return r
}

func prim_class_toString(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenObjectToValue1(tls, (*ObjClass)(unsafe.Pointer(uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Fname)
	return uint8(true1)
	return r
}

func prim_class_attributes(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = (*ObjClass)(unsafe.Pointer(uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).Fattributes
	return uint8(true1)
	return r
}

func prim_fiber_new(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var closure uintptr
	_ = closure
	if !(XvalidateFn(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13211) != 0) {
		return uint8(false1)
	}
	closure = uintptr(*(*Value)(unsafe.Pointer(args + 1*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	if (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).Farity > int32(1) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+13220, libc.Uint64FromInt64(46)-libc.Uint64FromInt32(1))
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenObjectToValue1(tls, XwrenNewFiber(tls, vm, closure))
	return uint8(true1)
	return r
}

func prim_fiber_abort(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = *(*Value)(unsafe.Pointer(args + 1*8))
	// If the error is explicitly null, it's not really an abort.
	return libc.BoolUint8(*(*Value)(unsafe.Pointer(args + 1*8)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)))
}

// C documentation
//
//	// Transfer execution to [fiber] coming from the current fiber whose stack has
//	// [args].
//	//
//	// [isCall] is true if [fiber] is being called and not transferred.
//	//
//	// [hasValue] is true if a value in [args] is being passed to the new fiber.
//	// Otherwise, `null` is implicitly being passed.
func runFiber(tls *libc.TLS, vm uintptr, fiber uintptr, args uintptr, isCall uint8, hasValue uint8, verb uintptr) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var v1, v2 uint64
	_, _ = v1, v2
	if wrenHasError1(tls, fiber) != 0 {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenStringFormat(tls, vm, __ccgo_ts+13266, libc.VaList(bp+8, verb))
		return uint8(false1)
	}
	if isCall != 0 {
		// You can't call a called fiber, but you can transfer directly to it,
		// which is why this check is gated on `isCall`. This way, after resuming a
		// suspended fiber, it will run and then return to the fiber that called it
		// and so on.
		if (*ObjFiber)(unsafe.Pointer(fiber)).Fcaller != libc.UintptrFromInt32(0) {
			(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+13293, libc.Uint64FromInt64(31)-libc.Uint64FromInt32(1))
			return uint8(false1)
		}
		if (*ObjFiber)(unsafe.Pointer(fiber)).Fstate == int32(FIBER_ROOT) {
			(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+13324, libc.Uint64FromInt64(24)-libc.Uint64FromInt32(1))
			return uint8(false1)
		}
		// Remember who ran it.
		(*ObjFiber)(unsafe.Pointer(fiber)).Fcaller = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
	}
	if (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames == 0 {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenStringFormat(tls, vm, __ccgo_ts+13348, libc.VaList(bp+8, verb))
		return uint8(false1)
	}
	// When the calling fiber resumes, we'll store the result of the call in its
	// stack. If the call has two arguments (the fiber and the value), we only
	// need one slot for the result, so discard the other slot now.
	if hasValue != 0 {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).FstackTop -= 8
	}
	if (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames == int32(1) && (*(*CallFrame)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).Fframes))).Fip == (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer((*(*CallFrame)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).Fframes))).Fclosure)).Ffn)).Fcode.Fdata {
		// The fiber is being started for the first time. If its function takes a
		// parameter, bind an argument to it.
		if (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer((*(*CallFrame)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).Fframes))).Fclosure)).Ffn)).Farity == int32(1) {
			if hasValue != 0 {
				v1 = *(*Value)(unsafe.Pointer(args + 1*8))
			} else {
				v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
			}
			*(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop)) = v1
			(*ObjFiber)(unsafe.Pointer(fiber)).FstackTop += 8
		}
	} else {
		// The fiber is being resumed, make yield() or transfer() return the result.
		if hasValue != 0 {
			v2 = *(*Value)(unsafe.Pointer(args + 1*8))
		} else {
			v2 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
		}
		*(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop + uintptr(-libc.Int32FromInt32(1))*8)) = v2
	}
	(*WrenVM)(unsafe.Pointer(vm)).Ffiber = fiber
	return uint8(false1)
}

func prim_fiber_call(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	return runFiber(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), args, uint8(true1), uint8(false1), __ccgo_ts+13375)
}

func prim_fiber_call1(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	return runFiber(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), args, uint8(true1), uint8(true1), __ccgo_ts+13375)
}

func prim_fiber_current(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenObjectToValue1(tls, (*WrenVM)(unsafe.Pointer(vm)).Ffiber)
	return uint8(true1)
	return r
}

func prim_fiber_error(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = (*ObjFiber)(unsafe.Pointer(uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).Ferror1
	return uint8(true1)
	return r
}

func prim_fiber_isDone(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var runFiber uintptr
	var v1 uint64
	_, _ = runFiber, v1
	runFiber = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	if (*ObjFiber)(unsafe.Pointer(runFiber)).FnumFrames == 0 || wrenHasError1(tls, runFiber) != 0 {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_fiber_suspend(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	// Switching to a null fiber tells the interpreter to stop and exit.
	(*WrenVM)(unsafe.Pointer(vm)).Ffiber = libc.UintptrFromInt32(0)
	(*WrenVM)(unsafe.Pointer(vm)).FapiStack = libc.UintptrFromInt32(0)
	return uint8(false1)
}

func prim_fiber_transfer(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	return runFiber(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), args, uint8(false1), uint8(false1), __ccgo_ts+13380)
}

func prim_fiber_transfer1(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	return runFiber(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), args, uint8(false1), uint8(true1), __ccgo_ts+13380)
}

func prim_fiber_transferError(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	runFiber(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), args, uint8(false1), uint8(true1), __ccgo_ts+13380)
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = *(*Value)(unsafe.Pointer(args + 1*8))
	return uint8(false1)
}

func prim_fiber_try(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	runFiber(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), args, uint8(true1), uint8(false1), __ccgo_ts+13392)
	// If we're switching to a valid fiber to try, remember that we're trying it.
	if !(wrenHasError1(tls, (*WrenVM)(unsafe.Pointer(vm)).Ffiber) != 0) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Fstate = int32(FIBER_TRY)
	}
	return uint8(false1)
}

func prim_fiber_try1(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	runFiber(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), args, uint8(true1), uint8(true1), __ccgo_ts+13392)
	// If we're switching to a valid fiber to try, remember that we're trying it.
	if !(wrenHasError1(tls, (*WrenVM)(unsafe.Pointer(vm)).Ffiber) != 0) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Fstate = int32(FIBER_TRY)
	}
	return uint8(false1)
}

func prim_fiber_yield(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var current uintptr
	_ = current
	current = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
	(*WrenVM)(unsafe.Pointer(vm)).Ffiber = (*ObjFiber)(unsafe.Pointer(current)).Fcaller
	// Unhook this fiber from the one that called it.
	(*ObjFiber)(unsafe.Pointer(current)).Fcaller = libc.UintptrFromInt32(0)
	(*ObjFiber)(unsafe.Pointer(current)).Fstate = int32(FIBER_OTHER)
	if (*WrenVM)(unsafe.Pointer(vm)).Ffiber != libc.UintptrFromInt32(0) {
		// Make the caller's run method return null.
		*(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).FstackTop + uintptr(-libc.Int32FromInt32(1))*8)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	}
	return uint8(false1)
}

func prim_fiber_yield1(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var current uintptr
	_ = current
	current = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
	(*WrenVM)(unsafe.Pointer(vm)).Ffiber = (*ObjFiber)(unsafe.Pointer(current)).Fcaller
	// Unhook this fiber from the one that called it.
	(*ObjFiber)(unsafe.Pointer(current)).Fcaller = libc.UintptrFromInt32(0)
	(*ObjFiber)(unsafe.Pointer(current)).Fstate = int32(FIBER_OTHER)
	if (*WrenVM)(unsafe.Pointer(vm)).Ffiber != libc.UintptrFromInt32(0) {
		// Make the caller's run method return the argument passed to yield.
		*(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).FstackTop + uintptr(-libc.Int32FromInt32(1))*8)) = *(*Value)(unsafe.Pointer(args + 1*8))
		// When the yielding fiber resumes, we'll store the result of the yield
		// call in its stack. Since Fiber.yield(value) has two arguments (the Fiber
		// class and the value) and we only need one slot for the result, discard
		// the other slot now.
		(*ObjFiber)(unsafe.Pointer(current)).FstackTop -= 8
	}
	return uint8(false1)
}

func prim_fn_new(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	if !(XvalidateFn(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13211) != 0) {
		return uint8(false1)
	}
	// The block argument is already a function, so just return it.
	*(*Value)(unsafe.Pointer(args)) = *(*Value)(unsafe.Pointer(args + 1*8))
	return uint8(true1)
	return r
}

func prim_fn_arity(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64((*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Ffn)).Farity))
	return uint8(true1)
	return r
}

func call_fn(tls *libc.TLS, vm uintptr, args uintptr, numArgs int32) {
	// +1 to include the function itself.
	wrenCallFunction1(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).Ffiber, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), numArgs+int32(1))
}

func prim_fn_call0(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, 0)
	return uint8(false1)
}

func prim_fn_call1(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(1))
	return uint8(false1)
}

func prim_fn_call2(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(2))
	return uint8(false1)
}

func prim_fn_call3(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(3))
	return uint8(false1)
}

func prim_fn_call4(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(4))
	return uint8(false1)
}

func prim_fn_call5(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(5))
	return uint8(false1)
}

func prim_fn_call6(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(6))
	return uint8(false1)
}

func prim_fn_call7(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(7))
	return uint8(false1)
}

func prim_fn_call8(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(8))
	return uint8(false1)
}

func prim_fn_call9(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(9))
	return uint8(false1)
}

func prim_fn_call10(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(10))
	return uint8(false1)
}

func prim_fn_call11(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(11))
	return uint8(false1)
}

func prim_fn_call12(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(12))
	return uint8(false1)
}

func prim_fn_call13(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(13))
	return uint8(false1)
}

func prim_fn_call14(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(14))
	return uint8(false1)
}

func prim_fn_call15(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(15))
	return uint8(false1)
}

func prim_fn_call16(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	call_fn(tls, vm, args, int32(16))
	return uint8(false1)
}

func prim_fn_toString(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = XwrenNewStringLength(tls, vm, __ccgo_ts+13396, libc.Uint64FromInt64(5)-libc.Uint64FromInt32(1))
	return uint8(true1)
	return r
}

// C documentation
//
//	// Creates a new list of size args[1], with all elements initialized to args[2].
func prim_list_filled(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var i, size uint32_t
	var list uintptr
	_, _, _ = i, list, size
	if !(XvalidateInt(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13401) != 0) {
		return uint8(false1)
	}
	if wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))) < libc.Float64FromInt32(0) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+13406, libc.Uint64FromInt64(25)-libc.Uint64FromInt32(1))
		return uint8(false1)
	}
	size = uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))))
	list = XwrenNewList(tls, vm, size)
	i = uint32(0)
	for {
		if !(i < size) {
			break
		}
		*(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(i)*8)) = *(*Value)(unsafe.Pointer(args + 2*8))
		goto _1
	_1:
		;
		i++
	}
	*(*Value)(unsafe.Pointer(args)) = wrenObjectToValue1(tls, list)
	return uint8(true1)
	return r
}

func prim_list_new(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenObjectToValue1(tls, XwrenNewList(tls, vm, uint32(0)))
	return uint8(true1)
	return r
}

func prim_list_add(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	XwrenValueBufferWrite(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000)))+24, *(*Value)(unsafe.Pointer(args + 1*8)))
	*(*Value)(unsafe.Pointer(args)) = *(*Value)(unsafe.Pointer(args + 1*8))
	return uint8(true1)
	return r
}

// C documentation
//
//	// Adds an element to the list and then returns the list itself. This is called
//	// by the compiler when compiling list literals instead of using add() to
//	// minimize stack churn.
func prim_list_addCore(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	XwrenValueBufferWrite(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000)))+24, *(*Value)(unsafe.Pointer(args + 1*8)))
	// Return the list.
	*(*Value)(unsafe.Pointer(args)) = *(*Value)(unsafe.Pointer(args))
	return uint8(true1)
	return r
}

func prim_list_clear(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	XwrenValueBufferClear(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000)))+24)
	*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	return uint8(true1)
	return r
}

func prim_list_count(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64((*ObjList)(unsafe.Pointer(uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Felements.Fcount))
	return uint8(true1)
	return r
}

func prim_list_insert(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var index uint32_t
	var list uintptr
	_, _ = index, list
	list = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// count + 1 here so you can "insert" at the very end.
	index = XvalidateIndex(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), libc.Uint32FromInt32((*ObjList)(unsafe.Pointer(list)).Felements.Fcount+int32(1)), __ccgo_ts+13431)
	if index == uint32(0xffffffff) {
		return uint8(false1)
	}
	XwrenListInsert(tls, vm, list, *(*Value)(unsafe.Pointer(args + 2*8)), index)
	*(*Value)(unsafe.Pointer(args)) = *(*Value)(unsafe.Pointer(args + 2*8))
	return uint8(true1)
	return r
}

func prim_list_iterate(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var index float64
	var list uintptr
	_, _ = index, list
	list = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// If we're starting the iteration, return the first index.
	if *(*Value)(unsafe.Pointer(args + 1*8)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) {
		if (*ObjList)(unsafe.Pointer(list)).Felements.Fcount == 0 {
			*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
			return uint8(true1)
		}
		*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Float64FromInt32(0))
		return uint8(true1)
	}
	if !(XvalidateInt(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13437) != 0) {
		return uint8(false1)
	}
	// Stop if we're out of bounds.
	index = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8)))
	if index < libc.Float64FromInt32(0) || index >= float64((*ObjList)(unsafe.Pointer(list)).Felements.Fcount-int32(1)) {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
		return uint8(true1)
	}
	// Otherwise, move to the next index.
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, index+libc.Float64FromInt32(1))
	return uint8(true1)
	return r
}

func prim_list_iteratorValue(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var index uint32_t
	var list uintptr
	_, _ = index, list
	list = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	index = XvalidateIndex(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), libc.Uint32FromInt32((*ObjList)(unsafe.Pointer(list)).Felements.Fcount), __ccgo_ts+13437)
	if index == uint32(0xffffffff) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = *(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(index)*8))
	return uint8(true1)
	return r
}

func prim_list_removeAt(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var index uint32_t
	var list uintptr
	_, _ = index, list
	list = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	index = XvalidateIndex(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), libc.Uint32FromInt32((*ObjList)(unsafe.Pointer(list)).Felements.Fcount), __ccgo_ts+13431)
	if index == uint32(0xffffffff) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = XwrenListRemoveAt(tls, vm, list, index)
	return uint8(true1)
	return r
}

func prim_list_removeValue(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var index int32
	var list uintptr
	_, _ = index, list
	list = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	index = XwrenListIndexOf(tls, vm, list, *(*Value)(unsafe.Pointer(args + 1*8)))
	if index == -int32(1) {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
		return uint8(true1)
	}
	*(*Value)(unsafe.Pointer(args)) = XwrenListRemoveAt(tls, vm, list, libc.Uint32FromInt32(index))
	return uint8(true1)
	return r
}

func prim_list_indexOf(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var list uintptr
	_ = list
	list = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(XwrenListIndexOf(tls, vm, list, *(*Value)(unsafe.Pointer(args + 1*8)))))
	return uint8(true1)
	return r
}

func prim_list_swap(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var a Value
	var indexA, indexB uint32_t
	var list uintptr
	_, _, _, _ = a, indexA, indexB, list
	list = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	indexA = XvalidateIndex(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), libc.Uint32FromInt32((*ObjList)(unsafe.Pointer(list)).Felements.Fcount), __ccgo_ts+13446)
	if indexA == uint32(0xffffffff) {
		return uint8(false1)
	}
	indexB = XvalidateIndex(tls, vm, *(*Value)(unsafe.Pointer(args + 2*8)), libc.Uint32FromInt32((*ObjList)(unsafe.Pointer(list)).Felements.Fcount), __ccgo_ts+13454)
	if indexB == uint32(0xffffffff) {
		return uint8(false1)
	}
	a = *(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(indexA)*8))
	*(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(indexA)*8)) = *(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(indexB)*8))
	*(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(indexB)*8)) = a
	*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	return uint8(true1)
	return r
}

func prim_list_subscript(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i, index, start uint32_t
	var list, result uintptr
	var _ /* count at bp+4 */ uint32_t
	var _ /* step at bp+0 */ int32
	_, _, _, _, _ = i, index, list, result, start
	list = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	if *(*Value)(unsafe.Pointer(args + 1*8))&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
		index = XvalidateIndex(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), libc.Uint32FromInt32((*ObjList)(unsafe.Pointer(list)).Felements.Fcount), __ccgo_ts+13462)
		if index == uint32(0xffffffff) {
			return uint8(false1)
		}
		*(*Value)(unsafe.Pointer(args)) = *(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(index)*8))
		return uint8(true1)
	}
	if !(wrenIsObjType1(tls, *(*Value)(unsafe.Pointer(args + 1*8)), int32(OBJ_RANGE)) != 0) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+13472, libc.Uint64FromInt64(39)-libc.Uint64FromInt32(1))
		return uint8(false1)
	}
	*(*uint32_t)(unsafe.Pointer(bp + 4)) = libc.Uint32FromInt32((*ObjList)(unsafe.Pointer(list)).Felements.Fcount)
	start = XcalculateRange(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args + 1*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), bp+4, bp)
	if start == uint32(0xffffffff) {
		return uint8(false1)
	}
	result = XwrenNewList(tls, vm, *(*uint32_t)(unsafe.Pointer(bp + 4)))
	i = uint32(0)
	for {
		if !(i < *(*uint32_t)(unsafe.Pointer(bp + 4))) {
			break
		}
		*(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(result)).Felements.Fdata + uintptr(i)*8)) = *(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(start+i*libc.Uint32FromInt32(*(*int32)(unsafe.Pointer(bp))))*8))
		goto _1
	_1:
		;
		i++
	}
	*(*Value)(unsafe.Pointer(args)) = wrenObjectToValue1(tls, result)
	return uint8(true1)
	return r
}

func prim_list_subscriptSetter(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var index uint32_t
	var list uintptr
	_, _ = index, list
	list = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	index = XvalidateIndex(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), libc.Uint32FromInt32((*ObjList)(unsafe.Pointer(list)).Felements.Fcount), __ccgo_ts+13462)
	if index == uint32(0xffffffff) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(index)*8)) = *(*Value)(unsafe.Pointer(args + 2*8))
	*(*Value)(unsafe.Pointer(args)) = *(*Value)(unsafe.Pointer(args + 2*8))
	return uint8(true1)
	return r
}

func prim_map_new(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenObjectToValue1(tls, XwrenNewMap(tls, vm))
	return uint8(true1)
	return r
}

func prim_map_subscript(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var map1 uintptr
	var value Value
	_, _ = map1, value
	if !(XvalidateKey(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8))) != 0) {
		return uint8(false1)
	}
	map1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	value = XwrenMapGet(tls, map1, *(*Value)(unsafe.Pointer(args + 1*8)))
	if value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED)) {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
		return uint8(true1)
	}
	*(*Value)(unsafe.Pointer(args)) = value
	return uint8(true1)
	return r
}

func prim_map_subscriptSetter(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	if !(XvalidateKey(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8))) != 0) {
		return uint8(false1)
	}
	XwrenMapSet(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), *(*Value)(unsafe.Pointer(args + 1*8)), *(*Value)(unsafe.Pointer(args + 2*8)))
	*(*Value)(unsafe.Pointer(args)) = *(*Value)(unsafe.Pointer(args + 2*8))
	return uint8(true1)
	return r
}

// C documentation
//
//	// Adds an entry to the map and then returns the map itself. This is called by
//	// the compiler when compiling map literals instead of using [_]=(_) to
//	// minimize stack churn.
func prim_map_addCore(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	if !(XvalidateKey(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8))) != 0) {
		return uint8(false1)
	}
	XwrenMapSet(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), *(*Value)(unsafe.Pointer(args + 1*8)), *(*Value)(unsafe.Pointer(args + 2*8)))
	// Return the map itself.
	*(*Value)(unsafe.Pointer(args)) = *(*Value)(unsafe.Pointer(args))
	return uint8(true1)
	return r
}

func prim_map_clear(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	XwrenMapClear(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	return uint8(true1)
	return r
}

func prim_map_containsKey(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var v1 uint64
	_ = v1
	if !(XvalidateKey(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8))) != 0) {
		return uint8(false1)
	}
	if !(XwrenMapGet(tls, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), *(*Value)(unsafe.Pointer(args + 1*8))) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED))) {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_map_count(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64((*ObjMap)(unsafe.Pointer(uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Fcount))
	return uint8(true1)
	return r
}

func prim_map_iterate(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var index uint32_t
	var map1 uintptr
	_, _ = index, map1
	map1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	if (*ObjMap)(unsafe.Pointer(map1)).Fcount == uint32(0) {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
		return uint8(true1)
	}
	// If we're starting the iteration, start at the first used entry.
	index = uint32(0)
	// Otherwise, start one past the last entry we stopped at.
	if !(*(*Value)(unsafe.Pointer(args + 1*8)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))) {
		if !(XvalidateInt(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13437) != 0) {
			return uint8(false1)
		}
		if wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))) < libc.Float64FromInt32(0) {
			*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
			return uint8(true1)
		}
		index = uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))))
		if index >= (*ObjMap)(unsafe.Pointer(map1)).Fcapacity {
			*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
			return uint8(true1)
		}
		// Advance the iterator.
		index++
	}
	// Find a used entry, if any.
	for {
		if !(index < (*ObjMap)(unsafe.Pointer(map1)).Fcapacity) {
			break
		}
		if !((*(*MapEntry)(unsafe.Pointer((*ObjMap)(unsafe.Pointer(map1)).Fentries + uintptr(index)*16))).Fkey == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED))) {
			*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(index))
			return uint8(true1)
		}
		goto _1
	_1:
		;
		index++
	}
	// If we get here, walked all of the entries.
	*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	return uint8(true1)
	return r
}

func prim_map_remove(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	if !(XvalidateKey(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8))) != 0) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = XwrenMapRemoveKey(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), *(*Value)(unsafe.Pointer(args + 1*8)))
	return uint8(true1)
	return r
}

func prim_map_keyIteratorValue(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var entry, map1 uintptr
	var index uint32_t
	_, _, _ = entry, index, map1
	map1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	index = XvalidateIndex(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), (*ObjMap)(unsafe.Pointer(map1)).Fcapacity, __ccgo_ts+13437)
	if index == uint32(0xffffffff) {
		return uint8(false1)
	}
	entry = (*ObjMap)(unsafe.Pointer(map1)).Fentries + uintptr(index)*16
	if (*MapEntry)(unsafe.Pointer(entry)).Fkey == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED)) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+13511, libc.Uint64FromInt64(22)-libc.Uint64FromInt32(1))
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = (*MapEntry)(unsafe.Pointer(entry)).Fkey
	return uint8(true1)
	return r
}

func prim_map_valueIteratorValue(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var entry, map1 uintptr
	var index uint32_t
	_, _, _ = entry, index, map1
	map1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	index = XvalidateIndex(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), (*ObjMap)(unsafe.Pointer(map1)).Fcapacity, __ccgo_ts+13437)
	if index == uint32(0xffffffff) {
		return uint8(false1)
	}
	entry = (*ObjMap)(unsafe.Pointer(map1)).Fentries + uintptr(index)*16
	if (*MapEntry)(unsafe.Pointer(entry)).Fkey == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED)) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+13511, libc.Uint64FromInt64(22)-libc.Uint64FromInt32(1))
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = (*MapEntry)(unsafe.Pointer(entry)).Fvalue
	return uint8(true1)
	return r
}

func prim_null_not(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	return uint8(true1)
	return r
}

func prim_null_toString(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = XwrenNewStringLength(tls, vm, __ccgo_ts+270, libc.Uint64FromInt64(5)-libc.Uint64FromInt32(1))
	return uint8(true1)
	return r
}

func prim_num_fromString(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var number float64
	var string1 uintptr
	var _ /* end at bp+0 */ uintptr
	_, _ = number, string1
	if !(XvalidateString(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13211) != 0) {
		return uint8(false1)
	}
	string1 = uintptr(*(*Value)(unsafe.Pointer(args + 1*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// Corner case: Can't parse an empty string.
	if (*ObjString)(unsafe.Pointer(string1)).Flength == uint32(0) {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
		return uint8(true1)
	}
	*(*int32)(unsafe.Pointer(libc.X__errno_location(tls))) = 0
	number = libc.Xstrtod(tls, string1+32, bp)
	// Skip past any trailing whitespace.
	for libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp))))) != int32('\000') && __isspace(tls, libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))))) != 0 {
		*(*uintptr)(unsafe.Pointer(bp))++
	}
	if *(*int32)(unsafe.Pointer(libc.X__errno_location(tls))) == int32(ERANGE) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+13533, libc.Uint64FromInt64(29)-libc.Uint64FromInt32(1))
		return uint8(false1)
	}
	// We must have consumed the entire string. Otherwise, it contains non-number
	// characters and we can't parse it.
	if *(*uintptr)(unsafe.Pointer(bp)) < string1+32+uintptr((*ObjString)(unsafe.Pointer(string1)).Flength) {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
		return uint8(true1)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, number)
	return uint8(true1)
	return r
}

// Defines a primitive on Num that calls infix [op] and returns [type].
func prim_num_infinity(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(libc.X__builtin_inff(tls)))
	return uint8(true1)
	return r
}

func prim_num_nan(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, wrenDoubleFromBits1(tls, libc.Uint64FromUint64(0x7FF8000000000000)))
	return uint8(true1)
	return r
}

func prim_num_pi(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(3.141592653589793))
	return uint8(true1)
	return r
}

func prim_num_tau(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(6.283185307179586))
	return uint8(true1)
	return r
}

func prim_num_largest(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(1.7976931348623157e+308))
	return uint8(true1)
	return r
}

func prim_num_smallest(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(2.2250738585072014e-308))
	return uint8(true1)
	return r
}

func prim_num_maxSafeInteger(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(9.007199254740991e+15))
	return uint8(true1)
	return r
}

func prim_num_minSafeInteger(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, -libc.Float64FromFloat64(9.007199254740991e+15))
	return uint8(true1)
	return r
}

// Defines a primitive on Num that calls infix [op] and returns [type].
func prim_num_minus(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))-wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))))
	return uint8(true1)
	return r
}

func prim_num_plus(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))+wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))))
	return uint8(true1)
	return r
}

func prim_num_multiply(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))*wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8)))))
	return uint8(true1)
	return r
}

func prim_num_divide(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))/wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))))
	return uint8(true1)
	return r
}

func prim_num_lt(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var v1 uint64
	_ = v1
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	if wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))) < wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))) {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_num_gt(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var v1 uint64
	_ = v1
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	if wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))) > wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))) {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_num_lte(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var v1 uint64
	_ = v1
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	if wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))) <= wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))) {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_num_gte(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var v1 uint64
	_ = v1
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	if wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))) >= wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))) {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

// Defines a primitive on Num that call infix bitwise [op].
func prim_num_bitwiseAnd(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var left, right uint32_t
	_, _ = left, right
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	left = uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))))
	right = uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))))
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(left&right))
	return uint8(true1)
	return r
}

func prim_num_bitwiseOr(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var left, right uint32_t
	_, _ = left, right
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	left = uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))))
	right = uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))))
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(left|right))
	return uint8(true1)
	return r
}

func prim_num_bitwiseXor(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var left, right uint32_t
	_, _ = left, right
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	left = uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))))
	right = uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))))
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(left^right))
	return uint8(true1)
	return r
}

func prim_num_bitwiseLeftShift(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var left, right uint32_t
	_, _ = left, right
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	left = uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))))
	right = uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))))
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(left<<right))
	return uint8(true1)
	return r
}

func prim_num_bitwiseRightShift(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var left, right uint32_t
	_, _ = left, right
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	left = uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))))
	right = uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))))
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(left>>right))
	return uint8(true1)
	return r
}

// Defines a primitive method on Num that returns the result of [fn].
func prim_num_abs(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xfabs(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_acos(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xacos(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_asin(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xasin(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_atan(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xatan(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_cbrt(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, wrenCbrt(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_ceil(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xceil(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_cos(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xcos(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_floor(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xfloor(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_negate(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, -wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))))
	return uint8(true1)
	return r
}

func prim_num_round(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.X__builtin_round(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_sin(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xsin(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_sqrt(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xsqrt(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_tan(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xtan(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_log(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xlog(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_log2(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.X__builtin_log2(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_exp(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xexp(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))
	return uint8(true1)
	return r
}

func prim_num_mod(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xfmod(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))), wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8)))))
	return uint8(true1)
	return r
}

func prim_num_eqeq(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var v1 uint64
	_ = v1
	if !(*(*Value)(unsafe.Pointer(args + 1*8))&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000)) {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
		return uint8(true1)
	}
	if wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))) == wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))) {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_num_bangeq(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var v1 uint64
	_ = v1
	if !(*(*Value)(unsafe.Pointer(args + 1*8))&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000)) {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
		return uint8(true1)
	}
	if wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))) != wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))) {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_num_bitwiseNot(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	// Bitwise operators always work on 32-bit unsigned ints.
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(^uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))))))
	return uint8(true1)
	return r
}

func prim_num_dotDot(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var from, to float64
	_, _ = from, to
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13576) != 0) {
		return uint8(false1)
	}
	from = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))
	to = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8)))
	*(*Value)(unsafe.Pointer(args)) = XwrenNewRange(tls, vm, from, to, uint8(true1))
	return uint8(true1)
	return r
}

func prim_num_dotDotDot(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var from, to float64
	_, _ = from, to
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13576) != 0) {
		return uint8(false1)
	}
	from = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))
	to = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8)))
	*(*Value)(unsafe.Pointer(args)) = XwrenNewRange(tls, vm, from, to, uint8(false1))
	return uint8(true1)
	return r
}

func prim_num_atan2(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13601) != 0) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xatan2(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))), wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8)))))
	return uint8(true1)
	return r
}

func prim_num_min(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var other, value, v1 float64
	_, _, _ = other, value, v1
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13609) != 0) {
		return uint8(false1)
	}
	value = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))
	other = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8)))
	if value <= other {
		v1 = value
	} else {
		v1 = other
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, v1)
	return uint8(true1)
	return r
}

func prim_num_max(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var other, value, v1 float64
	_, _, _ = other, value, v1
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13609) != 0) {
		return uint8(false1)
	}
	value = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))
	other = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8)))
	if value > other {
		v1 = value
	} else {
		v1 = other
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, v1)
	return uint8(true1)
	return r
}

func prim_num_clamp(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var max, min, result, value, v1, v2 float64
	_, _, _, _, _, _ = max, min, result, value, v1, v2
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13621) != 0) {
		return uint8(false1)
	}
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 2*8)), __ccgo_ts+13631) != 0) {
		return uint8(false1)
	}
	value = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))
	min = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8)))
	max = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 2*8)))
	if value < min {
		v1 = min
	} else {
		if value > max {
			v2 = max
		} else {
			v2 = value
		}
		v1 = v2
	}
	result = v1
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, result)
	return uint8(true1)
	return r
}

func prim_num_pow(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13641) != 0) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xpow(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))), wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8)))))
	return uint8(true1)
	return r
}

func prim_num_fraction(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* unused at bp+0 */ float64
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Xmodf(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))), bp))
	return uint8(true1)
	return r
}

func prim_num_isInfinity(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var v1 uint64
	var v2, v3 int32
	_, _, _ = v1, v2, v3
	if uint64(8) == uint64(4) {
		v2 = libc.BoolInt32(__FLOAT_BITS1(tls, float32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))&uint32(0x7fffffff) == uint32(0x7f800000))
	} else {
		if uint64(8) == uint64(8) {
			v3 = libc.BoolInt32(__DOUBLE_BITS1(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))))&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) == libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
		} else {
			v3 = libc.BoolInt32(libc.X__fpclassifyl(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))) == int32(FP_INFINITE))
		}
		v2 = v3
	}
	if v2 != 0 {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_num_isInteger(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var value float64
	var v1 uint64
	_, _ = value, v1
	value = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))
	if libc.BoolInt32(__DOUBLE_BITS1(tls, value)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 || libc.BoolInt32(__DOUBLE_BITS1(tls, value)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) == libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
		return uint8(true1)
	}
	if libc.X__builtin_trunc(tls, value) == value {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_num_isNan(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var v1 uint64
	var v2, v3 int32
	_, _, _ = v1, v2, v3
	if uint64(8) == uint64(4) {
		v2 = libc.BoolInt32(__FLOAT_BITS1(tls, float32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))))&uint32(0x7fffffff) > uint32(0x7f800000))
	} else {
		if uint64(8) == uint64(8) {
			v3 = libc.BoolInt32(__DOUBLE_BITS1(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))))&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
		} else {
			v3 = libc.BoolInt32(libc.X__fpclassifyl(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))) == FP_NAN)
		}
		v2 = v3
	}
	if v2 != 0 {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_num_sign(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var value float64
	_ = value
	value = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args)))
	if value > libc.Float64FromInt32(0) {
		*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Float64FromInt32(1))
		return uint8(true1)
	} else {
		if value < libc.Float64FromInt32(0) {
			*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(-libc.Int32FromInt32(1)))
			return uint8(true1)
		} else {
			*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Float64FromInt32(0))
			return uint8(true1)
		}
	}
	return r
}

func prim_num_toString(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = XwrenNumToString(tls, vm, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))))
	return uint8(true1)
	return r
}

func prim_num_truncate(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* integer at bp+0 */ float64
	libc.Xmodf(tls, wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args))), bp)
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, *(*float64)(unsafe.Pointer(bp)))
	return uint8(true1)
	return r
}

func prim_object_same(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var v1 uint64
	_ = v1
	if XwrenValuesEqual(tls, *(*Value)(unsafe.Pointer(args + 1*8)), *(*Value)(unsafe.Pointer(args + 2*8))) != 0 {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_object_not(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	return uint8(true1)
	return r
}

func prim_object_eqeq(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var v1 uint64
	_ = v1
	if XwrenValuesEqual(tls, *(*Value)(unsafe.Pointer(args)), *(*Value)(unsafe.Pointer(args + 1*8))) != 0 {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_object_bangeq(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var v1 uint64
	_ = v1
	if !(XwrenValuesEqual(tls, *(*Value)(unsafe.Pointer(args)), *(*Value)(unsafe.Pointer(args + 1*8))) != 0) {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_object_is(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var baseClassObj, classObj uintptr
	_, _ = baseClassObj, classObj
	if !(wrenIsObjType1(tls, *(*Value)(unsafe.Pointer(args + 1*8)), int32(OBJ_CLASS)) != 0) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+13653, libc.Uint64FromInt64(31)-libc.Uint64FromInt32(1))
		return uint8(false1)
	}
	classObj = XwrenGetClass(tls, vm, *(*Value)(unsafe.Pointer(args)))
	baseClassObj = uintptr(*(*Value)(unsafe.Pointer(args + 1*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// Walk the superclass chain looking for the class.
	for cond := true; cond; cond = classObj != libc.UintptrFromInt32(0) {
		if baseClassObj == classObj {
			*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
			return uint8(true1)
		}
		classObj = (*ObjClass)(unsafe.Pointer(classObj)).Fsuperclass
	}
	*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	return uint8(true1)
	return r
}

func prim_object_toString(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var name Value
	var obj uintptr
	_, _ = name, obj
	obj = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	name = wrenObjectToValue1(tls, (*ObjClass)(unsafe.Pointer((*Obj)(unsafe.Pointer(obj)).FclassObj)).Fname)
	*(*Value)(unsafe.Pointer(args)) = XwrenStringFormat(tls, vm, __ccgo_ts+13684, libc.VaList(bp+8, name))
	return uint8(true1)
	return r
}

func prim_object_type(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenObjectToValue1(tls, XwrenGetClass(tls, vm, *(*Value)(unsafe.Pointer(args))))
	return uint8(true1)
	return r
}

func prim_range_from(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, (*ObjRange)(unsafe.Pointer(uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Ffrom)
	return uint8(true1)
	return r
}

func prim_range_to(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, (*ObjRange)(unsafe.Pointer(uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Fto)
	return uint8(true1)
	return r
}

func prim_range_min(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var range1 uintptr
	_ = range1
	range1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.X__builtin_fmin(tls, (*ObjRange)(unsafe.Pointer(range1)).Ffrom, (*ObjRange)(unsafe.Pointer(range1)).Fto))
	return uint8(true1)
	return r
}

func prim_range_max(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var range1 uintptr
	_ = range1
	range1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.X__builtin_fmax(tls, (*ObjRange)(unsafe.Pointer(range1)).Ffrom, (*ObjRange)(unsafe.Pointer(range1)).Fto))
	return uint8(true1)
	return r
}

func prim_range_isInclusive(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var v1 uint64
	_ = v1
	if (*ObjRange)(unsafe.Pointer(uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).FisInclusive != 0 {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_range_iterate(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var iterator float64
	var range1 uintptr
	_, _ = iterator, range1
	range1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// Special case: empty range.
	if (*ObjRange)(unsafe.Pointer(range1)).Ffrom == (*ObjRange)(unsafe.Pointer(range1)).Fto && !((*ObjRange)(unsafe.Pointer(range1)).FisInclusive != 0) {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
		return uint8(true1)
	}
	// Start the iteration.
	if *(*Value)(unsafe.Pointer(args + 1*8)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) {
		*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, (*ObjRange)(unsafe.Pointer(range1)).Ffrom)
		return uint8(true1)
	}
	if !(XvalidateNum(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13437) != 0) {
		return uint8(false1)
	}
	iterator = wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8)))
	// Iterate towards [to] from [from].
	if (*ObjRange)(unsafe.Pointer(range1)).Ffrom < (*ObjRange)(unsafe.Pointer(range1)).Fto {
		iterator++
		if iterator > (*ObjRange)(unsafe.Pointer(range1)).Fto {
			*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
			return uint8(true1)
		}
	} else {
		iterator--
		if iterator < (*ObjRange)(unsafe.Pointer(range1)).Fto {
			*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
			return uint8(true1)
		}
	}
	if !((*ObjRange)(unsafe.Pointer(range1)).FisInclusive != 0) && iterator == (*ObjRange)(unsafe.Pointer(range1)).Fto {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
		return uint8(true1)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, iterator)
	return uint8(true1)
	return r
}

func prim_range_iteratorValue(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	// Assume the iterator is a number so that is the value of the range.
	*(*Value)(unsafe.Pointer(args)) = *(*Value)(unsafe.Pointer(args + 1*8))
	return uint8(true1)
	return r
}

func prim_range_toString(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var from, result, to Value
	var range1, v1 uintptr
	_, _, _, _, _ = from, range1, result, to, v1
	range1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	from = XwrenNumToString(tls, vm, (*ObjRange)(unsafe.Pointer(range1)).Ffrom)
	XwrenPushRoot(tls, vm, uintptr(from & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	to = XwrenNumToString(tls, vm, (*ObjRange)(unsafe.Pointer(range1)).Fto)
	XwrenPushRoot(tls, vm, uintptr(to & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	if (*ObjRange)(unsafe.Pointer(range1)).FisInclusive != 0 {
		v1 = __ccgo_ts
	} else {
		v1 = __ccgo_ts + 3
	}
	result = XwrenStringFormat(tls, vm, __ccgo_ts+13698, libc.VaList(bp+8, from, v1, to))
	XwrenPopRoot(tls, vm)
	XwrenPopRoot(tls, vm)
	*(*Value)(unsafe.Pointer(args)) = result
	return uint8(true1)
	return r
}

func prim_string_fromCodePoint(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var codePoint int32
	_ = codePoint
	if !(XvalidateInt(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13702) != 0) {
		return uint8(false1)
	}
	codePoint = int32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))))
	if codePoint < 0 {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+13713, libc.Uint64FromInt64(31)-libc.Uint64FromInt32(1))
		return uint8(false1)
	} else {
		if codePoint > int32(0x10ffff) {
			(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+13744, libc.Uint64FromInt64(44)-libc.Uint64FromInt32(1))
			return uint8(false1)
		}
	}
	*(*Value)(unsafe.Pointer(args)) = XwrenStringFromCodePoint(tls, vm, codePoint)
	return uint8(true1)
	return r
}

func prim_string_fromByte(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var byte1 int32
	_ = byte1
	if !(XvalidateInt(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13788) != 0) {
		return uint8(false1)
	}
	byte1 = int32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))))
	if byte1 < 0 {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+13793, libc.Uint64FromInt64(25)-libc.Uint64FromInt32(1))
		return uint8(false1)
	} else {
		if byte1 > int32(0xff) {
			(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+13818, libc.Uint64FromInt64(34)-libc.Uint64FromInt32(1))
			return uint8(false1)
		}
	}
	*(*Value)(unsafe.Pointer(args)) = XwrenStringFromByte(tls, vm, libc.Uint8FromInt32(byte1))
	return uint8(true1)
	return r
}

func prim_string_byteAt(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var index uint32_t
	var string1 uintptr
	_, _ = index, string1
	string1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	index = XvalidateIndex(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), (*ObjString)(unsafe.Pointer(string1)).Flength, __ccgo_ts+13431)
	if index == uint32(0xffffffff) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(*(*uint8)(unsafe.Pointer(string1 + 32 + uintptr(index)))))
	return uint8(true1)
	return r
}

func prim_string_byteCount(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64((*ObjString)(unsafe.Pointer(uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Flength))
	return uint8(true1)
	return r
}

func prim_string_codePointAt(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var bytes, string1 uintptr
	var index uint32_t
	_, _, _ = bytes, index, string1
	string1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	index = XvalidateIndex(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), (*ObjString)(unsafe.Pointer(string1)).Flength, __ccgo_ts+13431)
	if index == uint32(0xffffffff) {
		return uint8(false1)
	}
	// If we are in the middle of a UTF-8 sequence, indicate that.
	bytes = string1 + 32
	if libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytes + uintptr(index))))&int32(0xc0) == int32(0x80) {
		*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(-libc.Int32FromInt32(1)))
		return uint8(true1)
	}
	// Decode the UTF-8 sequence.
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(XwrenUtf8Decode(tls, string1+32+uintptr(index), (*ObjString)(unsafe.Pointer(string1)).Flength-index)))
	return uint8(true1)
	return r
}

func prim_string_contains(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var search, string1 uintptr
	var v1 uint64
	_, _, _ = search, string1, v1
	if !(XvalidateString(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13211) != 0) {
		return uint8(false1)
	}
	string1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	search = uintptr(*(*Value)(unsafe.Pointer(args + 1*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	if XwrenStringFind(tls, string1, search, uint32(0)) != uint32(0xffffffff) {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_string_endsWith(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var search, string1 uintptr
	var v1 uint64
	_, _, _ = search, string1, v1
	if !(XvalidateString(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13211) != 0) {
		return uint8(false1)
	}
	string1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	search = uintptr(*(*Value)(unsafe.Pointer(args + 1*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// Edge case: If the search string is longer then return false right away.
	if (*ObjString)(unsafe.Pointer(search)).Flength > (*ObjString)(unsafe.Pointer(string1)).Flength {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
		return uint8(true1)
	}
	if libc.Xmemcmp(tls, string1+32+uintptr((*ObjString)(unsafe.Pointer(string1)).Flength)-uintptr((*ObjString)(unsafe.Pointer(search)).Flength), search+32, uint64((*ObjString)(unsafe.Pointer(search)).Flength)) == 0 {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_string_indexOf1(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var index uint32_t
	var search, string1 uintptr
	var v1 int32
	_, _, _, _ = index, search, string1, v1
	if !(XvalidateString(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13211) != 0) {
		return uint8(false1)
	}
	string1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	search = uintptr(*(*Value)(unsafe.Pointer(args + 1*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	index = XwrenStringFind(tls, string1, search, uint32(0))
	if index == uint32(0xffffffff) {
		v1 = -int32(1)
	} else {
		v1 = libc.Int32FromUint32(index)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(v1))
	return uint8(true1)
	return r
}

func prim_string_indexOf2(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var index, start uint32_t
	var search, string1 uintptr
	var v1 int32
	_, _, _, _, _ = index, search, start, string1, v1
	if !(XvalidateString(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13211) != 0) {
		return uint8(false1)
	}
	string1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	search = uintptr(*(*Value)(unsafe.Pointer(args + 1*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	start = XvalidateIndex(tls, vm, *(*Value)(unsafe.Pointer(args + 2*8)), (*ObjString)(unsafe.Pointer(string1)).Flength, __ccgo_ts+13852)
	if start == uint32(0xffffffff) {
		return uint8(false1)
	}
	index = XwrenStringFind(tls, string1, search, start)
	if index == uint32(0xffffffff) {
		v1 = -int32(1)
	} else {
		v1 = libc.Int32FromUint32(index)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(v1))
	return uint8(true1)
	return r
}

func prim_string_iterate(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var index uint32_t
	var string1 uintptr
	_, _ = index, string1
	string1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// If we're starting the iteration, return the first index.
	if *(*Value)(unsafe.Pointer(args + 1*8)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) {
		if (*ObjString)(unsafe.Pointer(string1)).Flength == uint32(0) {
			*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
			return uint8(true1)
		}
		*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Float64FromInt32(0))
		return uint8(true1)
	}
	if !(XvalidateInt(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13437) != 0) {
		return uint8(false1)
	}
	if wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))) < libc.Float64FromInt32(0) {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
		return uint8(true1)
	}
	index = uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))))
	// Advance to the beginning of the next UTF-8 sequence.
	for cond := true; cond; cond = libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(string1 + 32 + uintptr(index))))&int32(0xc0) == int32(0x80) {
		index++
		if index >= (*ObjString)(unsafe.Pointer(string1)).Flength {
			*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
			return uint8(true1)
		}
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(index))
	return uint8(true1)
	return r
}

func prim_string_iterateByte(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var index uint32_t
	var string1 uintptr
	_, _ = index, string1
	string1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// If we're starting the iteration, return the first index.
	if *(*Value)(unsafe.Pointer(args + 1*8)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) {
		if (*ObjString)(unsafe.Pointer(string1)).Flength == uint32(0) {
			*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
			return uint8(true1)
		}
		*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, libc.Float64FromInt32(0))
		return uint8(true1)
	}
	if !(XvalidateInt(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13437) != 0) {
		return uint8(false1)
	}
	if wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))) < libc.Float64FromInt32(0) {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
		return uint8(true1)
	}
	index = uint32(wrenValueToNum1(tls, *(*Value)(unsafe.Pointer(args + 1*8))))
	// Advance to the next byte.
	index++
	if index >= (*ObjString)(unsafe.Pointer(string1)).Flength {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
		return uint8(true1)
	}
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(index))
	return uint8(true1)
	return r
}

func prim_string_iteratorValue(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var index uint32_t
	var string1 uintptr
	_, _ = index, string1
	string1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	index = XvalidateIndex(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), (*ObjString)(unsafe.Pointer(string1)).Flength, __ccgo_ts+13437)
	if index == uint32(0xffffffff) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = XwrenStringCodePointAt(tls, vm, string1, index)
	return uint8(true1)
	return r
}

func prim_string_startsWith(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	var search, string1 uintptr
	var v1 uint64
	_, _, _ = search, string1, v1
	if !(XvalidateString(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13211) != 0) {
		return uint8(false1)
	}
	string1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	search = uintptr(*(*Value)(unsafe.Pointer(args + 1*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// Edge case: If the search string is longer then return false right away.
	if (*ObjString)(unsafe.Pointer(search)).Flength > (*ObjString)(unsafe.Pointer(string1)).Flength {
		*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
		return uint8(true1)
	}
	if libc.Xmemcmp(tls, string1+32, search+32, uint64((*ObjString)(unsafe.Pointer(search)).Flength)) == 0 {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	*(*Value)(unsafe.Pointer(args)) = v1
	return uint8(true1)
	return r
}

func prim_string_plus(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	if !(XvalidateString(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), __ccgo_ts+13562) != 0) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = XwrenStringFormat(tls, vm, __ccgo_ts+13858, libc.VaList(bp+8, *(*Value)(unsafe.Pointer(args)), *(*Value)(unsafe.Pointer(args + 1*8))))
	return uint8(true1)
	return r
}

func prim_string_subscript(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var index, start int32
	var string1 uintptr
	var _ /* count at bp+4 */ uint32_t
	var _ /* step at bp+0 */ int32
	_, _, _ = index, start, string1
	string1 = uintptr(*(*Value)(unsafe.Pointer(args)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	if *(*Value)(unsafe.Pointer(args + 1*8))&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
		index = libc.Int32FromUint32(XvalidateIndex(tls, vm, *(*Value)(unsafe.Pointer(args + 1*8)), (*ObjString)(unsafe.Pointer(string1)).Flength, __ccgo_ts+13462))
		if index == -int32(1) {
			return uint8(false1)
		}
		*(*Value)(unsafe.Pointer(args)) = XwrenStringCodePointAt(tls, vm, string1, libc.Uint32FromInt32(index))
		return uint8(true1)
	}
	if !(wrenIsObjType1(tls, *(*Value)(unsafe.Pointer(args + 1*8)), int32(OBJ_RANGE)) != 0) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+13472, libc.Uint64FromInt64(39)-libc.Uint64FromInt32(1))
		return uint8(false1)
	}
	*(*uint32_t)(unsafe.Pointer(bp + 4)) = (*ObjString)(unsafe.Pointer(string1)).Flength
	start = libc.Int32FromUint32(XcalculateRange(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args + 1*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), bp+4, bp))
	if start == -int32(1) {
		return uint8(false1)
	}
	*(*Value)(unsafe.Pointer(args)) = XwrenNewStringFromRange(tls, vm, string1, start, *(*uint32_t)(unsafe.Pointer(bp + 4)), *(*int32)(unsafe.Pointer(bp)))
	return uint8(true1)
	return r
}

func prim_string_toString(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = *(*Value)(unsafe.Pointer(args))
	return uint8(true1)
	return r
}

func prim_system_clock(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	*(*Value)(unsafe.Pointer(args)) = wrenNumToValue1(tls, float64(libc.Xclock(tls))/libc.Float64FromInt64(1000000))
	return uint8(true1)
	return r
}

func prim_system_gc(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	XwrenCollectGarbage(tls, vm)
	*(*Value)(unsafe.Pointer(args)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	return uint8(true1)
	return r
}

func prim_system_writeString(tls *libc.TLS, vm uintptr, args uintptr) (r uint8) {
	if (*WrenVM)(unsafe.Pointer(vm)).Fconfig.FwriteFn != libc.UintptrFromInt32(0) {
		(*(*func(*libc.TLS, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*WrenVM)(unsafe.Pointer(vm)).Fconfig.FwriteFn})))(tls, vm, uintptr(*(*Value)(unsafe.Pointer(args + 1*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000)))+32)
	}
	*(*Value)(unsafe.Pointer(args)) = *(*Value)(unsafe.Pointer(args + 1*8))
	return uint8(true1)
	return r
}

// C documentation
//
//	// Creates either the Object or Class class in the core module with [name].
func defineClass(tls *libc.TLS, vm uintptr, module uintptr, name uintptr) (r uintptr) {
	var classObj, nameString uintptr
	_, _ = classObj, nameString
	nameString = uintptr(XwrenNewString(tls, vm, name) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	XwrenPushRoot(tls, vm, nameString)
	classObj = XwrenNewSingleClass(tls, vm, 0, nameString)
	XwrenDefineVariable(tls, vm, module, name, uint64((*ObjString)(unsafe.Pointer(nameString)).Flength), wrenObjectToValue1(tls, classObj), libc.UintptrFromInt32(0))
	XwrenPopRoot(tls, vm)
	return classObj
}

func XwrenInitializeCore(tls *libc.TLS, vm uintptr) {
	bp := tls.Alloc(2544)
	defer tls.Free(2544)
	var coreModule, obj, objectMetaclass, systemClass uintptr
	var symbol, symbol1, symbol10, symbol100, symbol101, symbol102, symbol103, symbol104, symbol105, symbol106, symbol107, symbol108, symbol109, symbol11, symbol110, symbol111, symbol112, symbol113, symbol114, symbol115, symbol116, symbol117, symbol118, symbol119, symbol12, symbol120, symbol121, symbol122, symbol123, symbol124, symbol125, symbol126, symbol127, symbol128, symbol129, symbol13, symbol130, symbol131, symbol132, symbol133, symbol134, symbol135, symbol136, symbol137, symbol138, symbol139, symbol14, symbol140, symbol141, symbol142, symbol143, symbol144, symbol145, symbol146, symbol147, symbol148, symbol149, symbol15, symbol150, symbol151, symbol152, symbol153, symbol154, symbol155, symbol156, symbol157, symbol158, symbol16, symbol17, symbol18, symbol19, symbol2, symbol20, symbol21, symbol22, symbol23, symbol24, symbol25, symbol26, symbol27, symbol28, symbol29, symbol3, symbol30, symbol31, symbol32, symbol33, symbol34, symbol35, symbol36, symbol37, symbol38, symbol39, symbol4, symbol40, symbol41, symbol42, symbol43, symbol44, symbol45, symbol46, symbol47, symbol48, symbol49, symbol5, symbol50, symbol51, symbol52, symbol53, symbol54, symbol55, symbol56, symbol57, symbol58, symbol59, symbol6, symbol60, symbol61, symbol62, symbol63, symbol64, symbol65, symbol66, symbol67, symbol68, symbol69, symbol7, symbol70, symbol71, symbol72, symbol73, symbol74, symbol75, symbol76, symbol77, symbol78, symbol79, symbol8, symbol80, symbol81, symbol82, symbol83, symbol84, symbol85, symbol86, symbol87, symbol88, symbol89, symbol9, symbol90, symbol91, symbol92, symbol93, symbol94, symbol95, symbol96, symbol97, symbol98, symbol99 int32
	var _ /* method at bp+0 */ Method
	var _ /* method at bp+1008 */ Method
	var _ /* method at bp+1024 */ Method
	var _ /* method at bp+1040 */ Method
	var _ /* method at bp+1056 */ Method
	var _ /* method at bp+1072 */ Method
	var _ /* method at bp+1088 */ Method
	var _ /* method at bp+1104 */ Method
	var _ /* method at bp+112 */ Method
	var _ /* method at bp+1120 */ Method
	var _ /* method at bp+1136 */ Method
	var _ /* method at bp+1152 */ Method
	var _ /* method at bp+1168 */ Method
	var _ /* method at bp+1184 */ Method
	var _ /* method at bp+1200 */ Method
	var _ /* method at bp+1216 */ Method
	var _ /* method at bp+1232 */ Method
	var _ /* method at bp+1248 */ Method
	var _ /* method at bp+1264 */ Method
	var _ /* method at bp+128 */ Method
	var _ /* method at bp+1280 */ Method
	var _ /* method at bp+1296 */ Method
	var _ /* method at bp+1312 */ Method
	var _ /* method at bp+1328 */ Method
	var _ /* method at bp+1344 */ Method
	var _ /* method at bp+1360 */ Method
	var _ /* method at bp+1376 */ Method
	var _ /* method at bp+1392 */ Method
	var _ /* method at bp+1408 */ Method
	var _ /* method at bp+1424 */ Method
	var _ /* method at bp+144 */ Method
	var _ /* method at bp+1440 */ Method
	var _ /* method at bp+1456 */ Method
	var _ /* method at bp+1472 */ Method
	var _ /* method at bp+1488 */ Method
	var _ /* method at bp+1504 */ Method
	var _ /* method at bp+1520 */ Method
	var _ /* method at bp+1536 */ Method
	var _ /* method at bp+1552 */ Method
	var _ /* method at bp+1568 */ Method
	var _ /* method at bp+1584 */ Method
	var _ /* method at bp+16 */ Method
	var _ /* method at bp+160 */ Method
	var _ /* method at bp+1600 */ Method
	var _ /* method at bp+1616 */ Method
	var _ /* method at bp+1632 */ Method
	var _ /* method at bp+1648 */ Method
	var _ /* method at bp+1664 */ Method
	var _ /* method at bp+1680 */ Method
	var _ /* method at bp+1696 */ Method
	var _ /* method at bp+1712 */ Method
	var _ /* method at bp+1728 */ Method
	var _ /* method at bp+1744 */ Method
	var _ /* method at bp+176 */ Method
	var _ /* method at bp+1760 */ Method
	var _ /* method at bp+1776 */ Method
	var _ /* method at bp+1792 */ Method
	var _ /* method at bp+1808 */ Method
	var _ /* method at bp+1824 */ Method
	var _ /* method at bp+1840 */ Method
	var _ /* method at bp+1856 */ Method
	var _ /* method at bp+1872 */ Method
	var _ /* method at bp+1888 */ Method
	var _ /* method at bp+1904 */ Method
	var _ /* method at bp+192 */ Method
	var _ /* method at bp+1920 */ Method
	var _ /* method at bp+1936 */ Method
	var _ /* method at bp+1952 */ Method
	var _ /* method at bp+1968 */ Method
	var _ /* method at bp+1984 */ Method
	var _ /* method at bp+2000 */ Method
	var _ /* method at bp+2016 */ Method
	var _ /* method at bp+2032 */ Method
	var _ /* method at bp+2048 */ Method
	var _ /* method at bp+2064 */ Method
	var _ /* method at bp+208 */ Method
	var _ /* method at bp+2080 */ Method
	var _ /* method at bp+2096 */ Method
	var _ /* method at bp+2112 */ Method
	var _ /* method at bp+2128 */ Method
	var _ /* method at bp+2144 */ Method
	var _ /* method at bp+2160 */ Method
	var _ /* method at bp+2176 */ Method
	var _ /* method at bp+2192 */ Method
	var _ /* method at bp+2208 */ Method
	var _ /* method at bp+2224 */ Method
	var _ /* method at bp+224 */ Method
	var _ /* method at bp+2240 */ Method
	var _ /* method at bp+2256 */ Method
	var _ /* method at bp+2272 */ Method
	var _ /* method at bp+2288 */ Method
	var _ /* method at bp+2304 */ Method
	var _ /* method at bp+2320 */ Method
	var _ /* method at bp+2336 */ Method
	var _ /* method at bp+2352 */ Method
	var _ /* method at bp+2368 */ Method
	var _ /* method at bp+2384 */ Method
	var _ /* method at bp+240 */ Method
	var _ /* method at bp+2400 */ Method
	var _ /* method at bp+2416 */ Method
	var _ /* method at bp+2432 */ Method
	var _ /* method at bp+2448 */ Method
	var _ /* method at bp+2464 */ Method
	var _ /* method at bp+2480 */ Method
	var _ /* method at bp+2496 */ Method
	var _ /* method at bp+2512 */ Method
	var _ /* method at bp+2528 */ Method
	var _ /* method at bp+256 */ Method
	var _ /* method at bp+272 */ Method
	var _ /* method at bp+288 */ Method
	var _ /* method at bp+304 */ Method
	var _ /* method at bp+32 */ Method
	var _ /* method at bp+320 */ Method
	var _ /* method at bp+336 */ Method
	var _ /* method at bp+352 */ Method
	var _ /* method at bp+368 */ Method
	var _ /* method at bp+384 */ Method
	var _ /* method at bp+400 */ Method
	var _ /* method at bp+416 */ Method
	var _ /* method at bp+432 */ Method
	var _ /* method at bp+448 */ Method
	var _ /* method at bp+464 */ Method
	var _ /* method at bp+48 */ Method
	var _ /* method at bp+480 */ Method
	var _ /* method at bp+496 */ Method
	var _ /* method at bp+512 */ Method
	var _ /* method at bp+528 */ Method
	var _ /* method at bp+544 */ Method
	var _ /* method at bp+560 */ Method
	var _ /* method at bp+576 */ Method
	var _ /* method at bp+592 */ Method
	var _ /* method at bp+608 */ Method
	var _ /* method at bp+624 */ Method
	var _ /* method at bp+64 */ Method
	var _ /* method at bp+640 */ Method
	var _ /* method at bp+656 */ Method
	var _ /* method at bp+672 */ Method
	var _ /* method at bp+688 */ Method
	var _ /* method at bp+704 */ Method
	var _ /* method at bp+720 */ Method
	var _ /* method at bp+736 */ Method
	var _ /* method at bp+752 */ Method
	var _ /* method at bp+768 */ Method
	var _ /* method at bp+784 */ Method
	var _ /* method at bp+80 */ Method
	var _ /* method at bp+800 */ Method
	var _ /* method at bp+816 */ Method
	var _ /* method at bp+832 */ Method
	var _ /* method at bp+848 */ Method
	var _ /* method at bp+864 */ Method
	var _ /* method at bp+880 */ Method
	var _ /* method at bp+896 */ Method
	var _ /* method at bp+912 */ Method
	var _ /* method at bp+928 */ Method
	var _ /* method at bp+944 */ Method
	var _ /* method at bp+96 */ Method
	var _ /* method at bp+960 */ Method
	var _ /* method at bp+976 */ Method
	var _ /* method at bp+992 */ Method
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = coreModule, obj, objectMetaclass, symbol, symbol1, symbol10, symbol100, symbol101, symbol102, symbol103, symbol104, symbol105, symbol106, symbol107, symbol108, symbol109, symbol11, symbol110, symbol111, symbol112, symbol113, symbol114, symbol115, symbol116, symbol117, symbol118, symbol119, symbol12, symbol120, symbol121, symbol122, symbol123, symbol124, symbol125, symbol126, symbol127, symbol128, symbol129, symbol13, symbol130, symbol131, symbol132, symbol133, symbol134, symbol135, symbol136, symbol137, symbol138, symbol139, symbol14, symbol140, symbol141, symbol142, symbol143, symbol144, symbol145, symbol146, symbol147, symbol148, symbol149, symbol15, symbol150, symbol151, symbol152, symbol153, symbol154, symbol155, symbol156, symbol157, symbol158, symbol16, symbol17, symbol18, symbol19, symbol2, symbol20, symbol21, symbol22, symbol23, symbol24, symbol25, symbol26, symbol27, symbol28, symbol29, symbol3, symbol30, symbol31, symbol32, symbol33, symbol34, symbol35, symbol36, symbol37, symbol38, symbol39, symbol4, symbol40, symbol41, symbol42, symbol43, symbol44, symbol45, symbol46, symbol47, symbol48, symbol49, symbol5, symbol50, symbol51, symbol52, symbol53, symbol54, symbol55, symbol56, symbol57, symbol58, symbol59, symbol6, symbol60, symbol61, symbol62, symbol63, symbol64, symbol65, symbol66, symbol67, symbol68, symbol69, symbol7, symbol70, symbol71, symbol72, symbol73, symbol74, symbol75, symbol76, symbol77, symbol78, symbol79, symbol8, symbol80, symbol81, symbol82, symbol83, symbol84, symbol85, symbol86, symbol87, symbol88, symbol89, symbol9, symbol90, symbol91, symbol92, symbol93, symbol94, symbol95, symbol96, symbol97, symbol98, symbol99, systemClass
	coreModule = XwrenNewModule(tls, vm, libc.UintptrFromInt32(0))
	XwrenPushRoot(tls, vm, coreModule)
	// The core module's key is null in the module map.
	XwrenMapSet(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).Fmodules, libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)), wrenObjectToValue1(tls, coreModule))
	XwrenPopRoot(tls, vm) // coreModule.
	// Define the root Object class. This has to be done a little specially
	// because it has no superclass.
	(*WrenVM)(unsafe.Pointer(vm)).FobjectClass = defineClass(tls, vm, coreModule, __ccgo_ts+3238)
	symbol = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+29, libc.Xstrlen(tls, __ccgo_ts+29))
	(*(*Method)(unsafe.Pointer(bp))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 8)) = __ccgo_fp(prim_object_not)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FobjectClass, symbol, *(*Method)(unsafe.Pointer(bp)))
	symbol1 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13861, libc.Xstrlen(tls, __ccgo_ts+13861))
	(*(*Method)(unsafe.Pointer(bp + 16))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 16 + 8)) = __ccgo_fp(prim_object_eqeq)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FobjectClass, symbol1, *(*Method)(unsafe.Pointer(bp + 16)))
	symbol2 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13867, libc.Xstrlen(tls, __ccgo_ts+13867))
	(*(*Method)(unsafe.Pointer(bp + 32))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 32 + 8)) = __ccgo_fp(prim_object_bangeq)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FobjectClass, symbol2, *(*Method)(unsafe.Pointer(bp + 32)))
	symbol3 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13873, libc.Xstrlen(tls, __ccgo_ts+13873))
	(*(*Method)(unsafe.Pointer(bp + 48))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 48 + 8)) = __ccgo_fp(prim_object_is)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FobjectClass, symbol3, *(*Method)(unsafe.Pointer(bp + 48)))
	symbol4 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13879, libc.Xstrlen(tls, __ccgo_ts+13879))
	(*(*Method)(unsafe.Pointer(bp + 64))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 64 + 8)) = __ccgo_fp(prim_object_toString)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FobjectClass, symbol4, *(*Method)(unsafe.Pointer(bp + 64)))
	symbol5 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13888, libc.Xstrlen(tls, __ccgo_ts+13888))
	(*(*Method)(unsafe.Pointer(bp + 80))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 80 + 8)) = __ccgo_fp(prim_object_type)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FobjectClass, symbol5, *(*Method)(unsafe.Pointer(bp + 80)))
	// Now we can define Class, which is a subclass of Object.
	(*WrenVM)(unsafe.Pointer(vm)).FclassClass = defineClass(tls, vm, coreModule, __ccgo_ts+13893)
	XwrenBindSuperclass(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FclassClass, (*WrenVM)(unsafe.Pointer(vm)).FobjectClass)
	symbol6 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13899, libc.Xstrlen(tls, __ccgo_ts+13899))
	(*(*Method)(unsafe.Pointer(bp + 96))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 96 + 8)) = __ccgo_fp(prim_class_name)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FclassClass, symbol6, *(*Method)(unsafe.Pointer(bp + 96)))
	symbol7 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13904, libc.Xstrlen(tls, __ccgo_ts+13904))
	(*(*Method)(unsafe.Pointer(bp + 112))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 112 + 8)) = __ccgo_fp(prim_class_supertype)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FclassClass, symbol7, *(*Method)(unsafe.Pointer(bp + 112)))
	symbol8 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13879, libc.Xstrlen(tls, __ccgo_ts+13879))
	(*(*Method)(unsafe.Pointer(bp + 128))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 128 + 8)) = __ccgo_fp(prim_class_toString)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FclassClass, symbol8, *(*Method)(unsafe.Pointer(bp + 128)))
	symbol9 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13914, libc.Xstrlen(tls, __ccgo_ts+13914))
	(*(*Method)(unsafe.Pointer(bp + 144))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 144 + 8)) = __ccgo_fp(prim_class_attributes)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FclassClass, symbol9, *(*Method)(unsafe.Pointer(bp + 144)))
	// Finally, we can define Object's metaclass which is a subclass of Class.
	objectMetaclass = defineClass(tls, vm, coreModule, __ccgo_ts+13925)
	// Wire up the metaclass relationships now that all three classes are built.
	(*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FobjectClass)).Fobj.FclassObj = objectMetaclass
	(*ObjClass)(unsafe.Pointer(objectMetaclass)).Fobj.FclassObj = (*WrenVM)(unsafe.Pointer(vm)).FclassClass
	(*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FclassClass)).Fobj.FclassObj = (*WrenVM)(unsafe.Pointer(vm)).FclassClass
	// Do this after wiring up the metaclasses so objectMetaclass doesn't get
	// collected.
	XwrenBindSuperclass(tls, vm, objectMetaclass, (*WrenVM)(unsafe.Pointer(vm)).FclassClass)
	symbol10 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13942, libc.Xstrlen(tls, __ccgo_ts+13942))
	(*(*Method)(unsafe.Pointer(bp + 160))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 160 + 8)) = __ccgo_fp(prim_object_same)
	XwrenBindMethod(tls, vm, objectMetaclass, symbol10, *(*Method)(unsafe.Pointer(bp + 160)))
	// The core class diagram ends up looking like this, where single lines point
	// to a class's superclass, and double lines point to its metaclass:
	//
	//        .------------------------------------. .====.
	//        |                  .---------------. | #    #
	//        v                  |               v | v    #
	//   .---------.   .-------------------.   .-------.  #
	//   | Object  |==>| Object metaclass  |==>| Class |=="
	//   '---------'   '-------------------'   '-------'
	//        ^                                 ^ ^ ^ ^
	//        |                  .--------------' # | #
	//        |                  |                # | #
	//   .---------.   .-------------------.      # | # -.
	//   |  Base   |==>|  Base metaclass   |======" | #  |
	//   '---------'   '-------------------'        | #  |
	//        ^                                     | #  |
	//        |                  .------------------' #  | Example classes
	//        |                  |                    #  |
	//   .---------.   .-------------------.          #  |
	//   | Derived |==>| Derived metaclass |=========="  |
	//   '---------'   '-------------------'            -'
	// The rest of the classes can now be defined normally.
	XwrenInterpret(tls, vm, libc.UintptrFromInt32(0), coreModuleSource)
	(*WrenVM)(unsafe.Pointer(vm)).FboolClass = uintptr(XwrenFindVariable(tls, vm, coreModule, __ccgo_ts+13952) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	symbol11 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13879, libc.Xstrlen(tls, __ccgo_ts+13879))
	(*(*Method)(unsafe.Pointer(bp + 176))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 176 + 8)) = __ccgo_fp(prim_bool_toString)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FboolClass, symbol11, *(*Method)(unsafe.Pointer(bp + 176)))
	symbol12 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+29, libc.Xstrlen(tls, __ccgo_ts+29))
	(*(*Method)(unsafe.Pointer(bp + 192))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 192 + 8)) = __ccgo_fp(prim_bool_not)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FboolClass, symbol12, *(*Method)(unsafe.Pointer(bp + 192)))
	(*WrenVM)(unsafe.Pointer(vm)).FfiberClass = uintptr(XwrenFindVariable(tls, vm, coreModule, __ccgo_ts+13957) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	symbol13 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13963, libc.Xstrlen(tls, __ccgo_ts+13963))
	(*(*Method)(unsafe.Pointer(bp + 208))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 208 + 8)) = __ccgo_fp(prim_fiber_new)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FfiberClass)).Fobj.FclassObj, symbol13, *(*Method)(unsafe.Pointer(bp + 208)))
	symbol14 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13970, libc.Xstrlen(tls, __ccgo_ts+13970))
	(*(*Method)(unsafe.Pointer(bp + 224))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 224 + 8)) = __ccgo_fp(prim_fiber_abort)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FfiberClass)).Fobj.FclassObj, symbol14, *(*Method)(unsafe.Pointer(bp + 224)))
	symbol15 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13979, libc.Xstrlen(tls, __ccgo_ts+13979))
	(*(*Method)(unsafe.Pointer(bp + 240))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 240 + 8)) = __ccgo_fp(prim_fiber_current)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FfiberClass)).Fobj.FclassObj, symbol15, *(*Method)(unsafe.Pointer(bp + 240)))
	symbol16 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13987, libc.Xstrlen(tls, __ccgo_ts+13987))
	(*(*Method)(unsafe.Pointer(bp + 256))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 256 + 8)) = __ccgo_fp(prim_fiber_suspend)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FfiberClass)).Fobj.FclassObj, symbol16, *(*Method)(unsafe.Pointer(bp + 256)))
	symbol17 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13997, libc.Xstrlen(tls, __ccgo_ts+13997))
	(*(*Method)(unsafe.Pointer(bp + 272))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 272 + 8)) = __ccgo_fp(prim_fiber_yield)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FfiberClass)).Fobj.FclassObj, symbol17, *(*Method)(unsafe.Pointer(bp + 272)))
	symbol18 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14005, libc.Xstrlen(tls, __ccgo_ts+14005))
	(*(*Method)(unsafe.Pointer(bp + 288))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 288 + 8)) = __ccgo_fp(prim_fiber_yield1)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FfiberClass)).Fobj.FclassObj, symbol18, *(*Method)(unsafe.Pointer(bp + 288)))
	symbol19 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14014, libc.Xstrlen(tls, __ccgo_ts+14014))
	(*(*Method)(unsafe.Pointer(bp + 304))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 304 + 8)) = __ccgo_fp(prim_fiber_call)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfiberClass, symbol19, *(*Method)(unsafe.Pointer(bp + 304)))
	symbol20 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14021, libc.Xstrlen(tls, __ccgo_ts+14021))
	(*(*Method)(unsafe.Pointer(bp + 320))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 320 + 8)) = __ccgo_fp(prim_fiber_call1)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfiberClass, symbol20, *(*Method)(unsafe.Pointer(bp + 320)))
	symbol21 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14029, libc.Xstrlen(tls, __ccgo_ts+14029))
	(*(*Method)(unsafe.Pointer(bp + 336))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 336 + 8)) = __ccgo_fp(prim_fiber_error)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfiberClass, symbol21, *(*Method)(unsafe.Pointer(bp + 336)))
	symbol22 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14035, libc.Xstrlen(tls, __ccgo_ts+14035))
	(*(*Method)(unsafe.Pointer(bp + 352))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 352 + 8)) = __ccgo_fp(prim_fiber_isDone)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfiberClass, symbol22, *(*Method)(unsafe.Pointer(bp + 352)))
	symbol23 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14042, libc.Xstrlen(tls, __ccgo_ts+14042))
	(*(*Method)(unsafe.Pointer(bp + 368))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 368 + 8)) = __ccgo_fp(prim_fiber_transfer)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfiberClass, symbol23, *(*Method)(unsafe.Pointer(bp + 368)))
	symbol24 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14053, libc.Xstrlen(tls, __ccgo_ts+14053))
	(*(*Method)(unsafe.Pointer(bp + 384))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 384 + 8)) = __ccgo_fp(prim_fiber_transfer1)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfiberClass, symbol24, *(*Method)(unsafe.Pointer(bp + 384)))
	symbol25 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14065, libc.Xstrlen(tls, __ccgo_ts+14065))
	(*(*Method)(unsafe.Pointer(bp + 400))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 400 + 8)) = __ccgo_fp(prim_fiber_transferError)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfiberClass, symbol25, *(*Method)(unsafe.Pointer(bp + 400)))
	symbol26 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14082, libc.Xstrlen(tls, __ccgo_ts+14082))
	(*(*Method)(unsafe.Pointer(bp + 416))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 416 + 8)) = __ccgo_fp(prim_fiber_try)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfiberClass, symbol26, *(*Method)(unsafe.Pointer(bp + 416)))
	symbol27 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14088, libc.Xstrlen(tls, __ccgo_ts+14088))
	(*(*Method)(unsafe.Pointer(bp + 432))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 432 + 8)) = __ccgo_fp(prim_fiber_try1)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfiberClass, symbol27, *(*Method)(unsafe.Pointer(bp + 432)))
	(*WrenVM)(unsafe.Pointer(vm)).FfnClass = uintptr(XwrenFindVariable(tls, vm, coreModule, __ccgo_ts+14095) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	symbol28 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13963, libc.Xstrlen(tls, __ccgo_ts+13963))
	(*(*Method)(unsafe.Pointer(bp + 448))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 448 + 8)) = __ccgo_fp(prim_fn_new)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FfnClass)).Fobj.FclassObj, symbol28, *(*Method)(unsafe.Pointer(bp + 448)))
	symbol29 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14098, libc.Xstrlen(tls, __ccgo_ts+14098))
	(*(*Method)(unsafe.Pointer(bp + 464))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 464 + 8)) = __ccgo_fp(prim_fn_arity)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol29, *(*Method)(unsafe.Pointer(bp + 464)))
	symbol30 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14014, libc.Xstrlen(tls, __ccgo_ts+14014))
	(*(*Method)(unsafe.Pointer(bp + 480))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 480 + 8)) = __ccgo_fp(prim_fn_call0)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol30, *(*Method)(unsafe.Pointer(bp + 480)))
	symbol31 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14021, libc.Xstrlen(tls, __ccgo_ts+14021))
	(*(*Method)(unsafe.Pointer(bp + 496))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 496 + 8)) = __ccgo_fp(prim_fn_call1)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol31, *(*Method)(unsafe.Pointer(bp + 496)))
	symbol32 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14104, libc.Xstrlen(tls, __ccgo_ts+14104))
	(*(*Method)(unsafe.Pointer(bp + 512))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 512 + 8)) = __ccgo_fp(prim_fn_call2)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol32, *(*Method)(unsafe.Pointer(bp + 512)))
	symbol33 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14114, libc.Xstrlen(tls, __ccgo_ts+14114))
	(*(*Method)(unsafe.Pointer(bp + 528))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 528 + 8)) = __ccgo_fp(prim_fn_call3)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol33, *(*Method)(unsafe.Pointer(bp + 528)))
	symbol34 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14126, libc.Xstrlen(tls, __ccgo_ts+14126))
	(*(*Method)(unsafe.Pointer(bp + 544))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 544 + 8)) = __ccgo_fp(prim_fn_call4)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol34, *(*Method)(unsafe.Pointer(bp + 544)))
	symbol35 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14140, libc.Xstrlen(tls, __ccgo_ts+14140))
	(*(*Method)(unsafe.Pointer(bp + 560))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 560 + 8)) = __ccgo_fp(prim_fn_call5)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol35, *(*Method)(unsafe.Pointer(bp + 560)))
	symbol36 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14156, libc.Xstrlen(tls, __ccgo_ts+14156))
	(*(*Method)(unsafe.Pointer(bp + 576))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 576 + 8)) = __ccgo_fp(prim_fn_call6)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol36, *(*Method)(unsafe.Pointer(bp + 576)))
	symbol37 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14174, libc.Xstrlen(tls, __ccgo_ts+14174))
	(*(*Method)(unsafe.Pointer(bp + 592))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 592 + 8)) = __ccgo_fp(prim_fn_call7)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol37, *(*Method)(unsafe.Pointer(bp + 592)))
	symbol38 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14194, libc.Xstrlen(tls, __ccgo_ts+14194))
	(*(*Method)(unsafe.Pointer(bp + 608))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 608 + 8)) = __ccgo_fp(prim_fn_call8)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol38, *(*Method)(unsafe.Pointer(bp + 608)))
	symbol39 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14216, libc.Xstrlen(tls, __ccgo_ts+14216))
	(*(*Method)(unsafe.Pointer(bp + 624))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 624 + 8)) = __ccgo_fp(prim_fn_call9)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol39, *(*Method)(unsafe.Pointer(bp + 624)))
	symbol40 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14240, libc.Xstrlen(tls, __ccgo_ts+14240))
	(*(*Method)(unsafe.Pointer(bp + 640))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 640 + 8)) = __ccgo_fp(prim_fn_call10)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol40, *(*Method)(unsafe.Pointer(bp + 640)))
	symbol41 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14266, libc.Xstrlen(tls, __ccgo_ts+14266))
	(*(*Method)(unsafe.Pointer(bp + 656))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 656 + 8)) = __ccgo_fp(prim_fn_call11)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol41, *(*Method)(unsafe.Pointer(bp + 656)))
	symbol42 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14294, libc.Xstrlen(tls, __ccgo_ts+14294))
	(*(*Method)(unsafe.Pointer(bp + 672))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 672 + 8)) = __ccgo_fp(prim_fn_call12)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol42, *(*Method)(unsafe.Pointer(bp + 672)))
	symbol43 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14324, libc.Xstrlen(tls, __ccgo_ts+14324))
	(*(*Method)(unsafe.Pointer(bp + 688))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 688 + 8)) = __ccgo_fp(prim_fn_call13)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol43, *(*Method)(unsafe.Pointer(bp + 688)))
	symbol44 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14356, libc.Xstrlen(tls, __ccgo_ts+14356))
	(*(*Method)(unsafe.Pointer(bp + 704))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 704 + 8)) = __ccgo_fp(prim_fn_call14)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol44, *(*Method)(unsafe.Pointer(bp + 704)))
	symbol45 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14390, libc.Xstrlen(tls, __ccgo_ts+14390))
	(*(*Method)(unsafe.Pointer(bp + 720))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 720 + 8)) = __ccgo_fp(prim_fn_call15)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol45, *(*Method)(unsafe.Pointer(bp + 720)))
	symbol46 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14426, libc.Xstrlen(tls, __ccgo_ts+14426))
	(*(*Method)(unsafe.Pointer(bp + 736))).Ftype1 = int32(METHOD_FUNCTION_CALL)
	*(*Primitive)(unsafe.Pointer(bp + 736 + 8)) = __ccgo_fp(prim_fn_call16)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol46, *(*Method)(unsafe.Pointer(bp + 736)))
	symbol47 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13879, libc.Xstrlen(tls, __ccgo_ts+13879))
	(*(*Method)(unsafe.Pointer(bp + 752))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 752 + 8)) = __ccgo_fp(prim_fn_toString)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FfnClass, symbol47, *(*Method)(unsafe.Pointer(bp + 752)))
	(*WrenVM)(unsafe.Pointer(vm)).FnullClass = uintptr(XwrenFindVariable(tls, vm, coreModule, __ccgo_ts+14464) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	symbol48 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+29, libc.Xstrlen(tls, __ccgo_ts+29))
	(*(*Method)(unsafe.Pointer(bp + 768))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 768 + 8)) = __ccgo_fp(prim_null_not)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnullClass, symbol48, *(*Method)(unsafe.Pointer(bp + 768)))
	symbol49 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13879, libc.Xstrlen(tls, __ccgo_ts+13879))
	(*(*Method)(unsafe.Pointer(bp + 784))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 784 + 8)) = __ccgo_fp(prim_null_toString)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnullClass, symbol49, *(*Method)(unsafe.Pointer(bp + 784)))
	(*WrenVM)(unsafe.Pointer(vm)).FnumClass = uintptr(XwrenFindVariable(tls, vm, coreModule, __ccgo_ts+14469) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	symbol50 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14473, libc.Xstrlen(tls, __ccgo_ts+14473))
	(*(*Method)(unsafe.Pointer(bp + 800))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 800 + 8)) = __ccgo_fp(prim_num_fromString)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FnumClass)).Fobj.FclassObj, symbol50, *(*Method)(unsafe.Pointer(bp + 800)))
	symbol51 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14487, libc.Xstrlen(tls, __ccgo_ts+14487))
	(*(*Method)(unsafe.Pointer(bp + 816))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 816 + 8)) = __ccgo_fp(prim_num_infinity)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FnumClass)).Fobj.FclassObj, symbol51, *(*Method)(unsafe.Pointer(bp + 816)))
	symbol52 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14496, libc.Xstrlen(tls, __ccgo_ts+14496))
	(*(*Method)(unsafe.Pointer(bp + 832))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 832 + 8)) = __ccgo_fp(prim_num_nan)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FnumClass)).Fobj.FclassObj, symbol52, *(*Method)(unsafe.Pointer(bp + 832)))
	symbol53 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14500, libc.Xstrlen(tls, __ccgo_ts+14500))
	(*(*Method)(unsafe.Pointer(bp + 848))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 848 + 8)) = __ccgo_fp(prim_num_pi)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FnumClass)).Fobj.FclassObj, symbol53, *(*Method)(unsafe.Pointer(bp + 848)))
	symbol54 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14503, libc.Xstrlen(tls, __ccgo_ts+14503))
	(*(*Method)(unsafe.Pointer(bp + 864))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 864 + 8)) = __ccgo_fp(prim_num_tau)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FnumClass)).Fobj.FclassObj, symbol54, *(*Method)(unsafe.Pointer(bp + 864)))
	symbol55 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14507, libc.Xstrlen(tls, __ccgo_ts+14507))
	(*(*Method)(unsafe.Pointer(bp + 880))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 880 + 8)) = __ccgo_fp(prim_num_largest)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FnumClass)).Fobj.FclassObj, symbol55, *(*Method)(unsafe.Pointer(bp + 880)))
	symbol56 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14515, libc.Xstrlen(tls, __ccgo_ts+14515))
	(*(*Method)(unsafe.Pointer(bp + 896))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 896 + 8)) = __ccgo_fp(prim_num_smallest)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FnumClass)).Fobj.FclassObj, symbol56, *(*Method)(unsafe.Pointer(bp + 896)))
	symbol57 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14524, libc.Xstrlen(tls, __ccgo_ts+14524))
	(*(*Method)(unsafe.Pointer(bp + 912))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 912 + 8)) = __ccgo_fp(prim_num_maxSafeInteger)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FnumClass)).Fobj.FclassObj, symbol57, *(*Method)(unsafe.Pointer(bp + 912)))
	symbol58 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14539, libc.Xstrlen(tls, __ccgo_ts+14539))
	(*(*Method)(unsafe.Pointer(bp + 928))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 928 + 8)) = __ccgo_fp(prim_num_minSafeInteger)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FnumClass)).Fobj.FclassObj, symbol58, *(*Method)(unsafe.Pointer(bp + 928)))
	symbol59 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14554, libc.Xstrlen(tls, __ccgo_ts+14554))
	(*(*Method)(unsafe.Pointer(bp + 944))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 944 + 8)) = __ccgo_fp(prim_num_minus)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol59, *(*Method)(unsafe.Pointer(bp + 944)))
	symbol60 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14559, libc.Xstrlen(tls, __ccgo_ts+14559))
	(*(*Method)(unsafe.Pointer(bp + 960))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 960 + 8)) = __ccgo_fp(prim_num_plus)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol60, *(*Method)(unsafe.Pointer(bp + 960)))
	symbol61 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14564, libc.Xstrlen(tls, __ccgo_ts+14564))
	(*(*Method)(unsafe.Pointer(bp + 976))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 976 + 8)) = __ccgo_fp(prim_num_multiply)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol61, *(*Method)(unsafe.Pointer(bp + 976)))
	symbol62 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14569, libc.Xstrlen(tls, __ccgo_ts+14569))
	(*(*Method)(unsafe.Pointer(bp + 992))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 992 + 8)) = __ccgo_fp(prim_num_divide)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol62, *(*Method)(unsafe.Pointer(bp + 992)))
	symbol63 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14574, libc.Xstrlen(tls, __ccgo_ts+14574))
	(*(*Method)(unsafe.Pointer(bp + 1008))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1008 + 8)) = __ccgo_fp(prim_num_lt)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol63, *(*Method)(unsafe.Pointer(bp + 1008)))
	symbol64 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14579, libc.Xstrlen(tls, __ccgo_ts+14579))
	(*(*Method)(unsafe.Pointer(bp + 1024))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1024 + 8)) = __ccgo_fp(prim_num_gt)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol64, *(*Method)(unsafe.Pointer(bp + 1024)))
	symbol65 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14584, libc.Xstrlen(tls, __ccgo_ts+14584))
	(*(*Method)(unsafe.Pointer(bp + 1040))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1040 + 8)) = __ccgo_fp(prim_num_lte)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol65, *(*Method)(unsafe.Pointer(bp + 1040)))
	symbol66 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14590, libc.Xstrlen(tls, __ccgo_ts+14590))
	(*(*Method)(unsafe.Pointer(bp + 1056))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1056 + 8)) = __ccgo_fp(prim_num_gte)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol66, *(*Method)(unsafe.Pointer(bp + 1056)))
	symbol67 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14596, libc.Xstrlen(tls, __ccgo_ts+14596))
	(*(*Method)(unsafe.Pointer(bp + 1072))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1072 + 8)) = __ccgo_fp(prim_num_bitwiseAnd)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol67, *(*Method)(unsafe.Pointer(bp + 1072)))
	symbol68 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14601, libc.Xstrlen(tls, __ccgo_ts+14601))
	(*(*Method)(unsafe.Pointer(bp + 1088))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1088 + 8)) = __ccgo_fp(prim_num_bitwiseOr)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol68, *(*Method)(unsafe.Pointer(bp + 1088)))
	symbol69 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14606, libc.Xstrlen(tls, __ccgo_ts+14606))
	(*(*Method)(unsafe.Pointer(bp + 1104))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1104 + 8)) = __ccgo_fp(prim_num_bitwiseXor)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol69, *(*Method)(unsafe.Pointer(bp + 1104)))
	symbol70 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14611, libc.Xstrlen(tls, __ccgo_ts+14611))
	(*(*Method)(unsafe.Pointer(bp + 1120))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1120 + 8)) = __ccgo_fp(prim_num_bitwiseLeftShift)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol70, *(*Method)(unsafe.Pointer(bp + 1120)))
	symbol71 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14617, libc.Xstrlen(tls, __ccgo_ts+14617))
	(*(*Method)(unsafe.Pointer(bp + 1136))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1136 + 8)) = __ccgo_fp(prim_num_bitwiseRightShift)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol71, *(*Method)(unsafe.Pointer(bp + 1136)))
	symbol72 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14623, libc.Xstrlen(tls, __ccgo_ts+14623))
	(*(*Method)(unsafe.Pointer(bp + 1152))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1152 + 8)) = __ccgo_fp(prim_num_abs)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol72, *(*Method)(unsafe.Pointer(bp + 1152)))
	symbol73 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14627, libc.Xstrlen(tls, __ccgo_ts+14627))
	(*(*Method)(unsafe.Pointer(bp + 1168))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1168 + 8)) = __ccgo_fp(prim_num_acos)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol73, *(*Method)(unsafe.Pointer(bp + 1168)))
	symbol74 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14632, libc.Xstrlen(tls, __ccgo_ts+14632))
	(*(*Method)(unsafe.Pointer(bp + 1184))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1184 + 8)) = __ccgo_fp(prim_num_asin)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol74, *(*Method)(unsafe.Pointer(bp + 1184)))
	symbol75 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14637, libc.Xstrlen(tls, __ccgo_ts+14637))
	(*(*Method)(unsafe.Pointer(bp + 1200))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1200 + 8)) = __ccgo_fp(prim_num_atan)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol75, *(*Method)(unsafe.Pointer(bp + 1200)))
	symbol76 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14642, libc.Xstrlen(tls, __ccgo_ts+14642))
	(*(*Method)(unsafe.Pointer(bp + 1216))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1216 + 8)) = __ccgo_fp(prim_num_cbrt)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol76, *(*Method)(unsafe.Pointer(bp + 1216)))
	symbol77 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14647, libc.Xstrlen(tls, __ccgo_ts+14647))
	(*(*Method)(unsafe.Pointer(bp + 1232))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1232 + 8)) = __ccgo_fp(prim_num_ceil)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol77, *(*Method)(unsafe.Pointer(bp + 1232)))
	symbol78 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14652, libc.Xstrlen(tls, __ccgo_ts+14652))
	(*(*Method)(unsafe.Pointer(bp + 1248))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1248 + 8)) = __ccgo_fp(prim_num_cos)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol78, *(*Method)(unsafe.Pointer(bp + 1248)))
	symbol79 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14656, libc.Xstrlen(tls, __ccgo_ts+14656))
	(*(*Method)(unsafe.Pointer(bp + 1264))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1264 + 8)) = __ccgo_fp(prim_num_floor)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol79, *(*Method)(unsafe.Pointer(bp + 1264)))
	symbol80 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15, libc.Xstrlen(tls, __ccgo_ts+15))
	(*(*Method)(unsafe.Pointer(bp + 1280))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1280 + 8)) = __ccgo_fp(prim_num_negate)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol80, *(*Method)(unsafe.Pointer(bp + 1280)))
	symbol81 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14662, libc.Xstrlen(tls, __ccgo_ts+14662))
	(*(*Method)(unsafe.Pointer(bp + 1296))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1296 + 8)) = __ccgo_fp(prim_num_round)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol81, *(*Method)(unsafe.Pointer(bp + 1296)))
	symbol82 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14668, libc.Xstrlen(tls, __ccgo_ts+14668))
	(*(*Method)(unsafe.Pointer(bp + 1312))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1312 + 8)) = __ccgo_fp(prim_num_min)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol82, *(*Method)(unsafe.Pointer(bp + 1312)))
	symbol83 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14675, libc.Xstrlen(tls, __ccgo_ts+14675))
	(*(*Method)(unsafe.Pointer(bp + 1328))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1328 + 8)) = __ccgo_fp(prim_num_max)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol83, *(*Method)(unsafe.Pointer(bp + 1328)))
	symbol84 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14682, libc.Xstrlen(tls, __ccgo_ts+14682))
	(*(*Method)(unsafe.Pointer(bp + 1344))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1344 + 8)) = __ccgo_fp(prim_num_clamp)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol84, *(*Method)(unsafe.Pointer(bp + 1344)))
	symbol85 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14693, libc.Xstrlen(tls, __ccgo_ts+14693))
	(*(*Method)(unsafe.Pointer(bp + 1360))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1360 + 8)) = __ccgo_fp(prim_num_sin)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol85, *(*Method)(unsafe.Pointer(bp + 1360)))
	symbol86 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14697, libc.Xstrlen(tls, __ccgo_ts+14697))
	(*(*Method)(unsafe.Pointer(bp + 1376))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1376 + 8)) = __ccgo_fp(prim_num_sqrt)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol86, *(*Method)(unsafe.Pointer(bp + 1376)))
	symbol87 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14702, libc.Xstrlen(tls, __ccgo_ts+14702))
	(*(*Method)(unsafe.Pointer(bp + 1392))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1392 + 8)) = __ccgo_fp(prim_num_tan)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol87, *(*Method)(unsafe.Pointer(bp + 1392)))
	symbol88 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14706, libc.Xstrlen(tls, __ccgo_ts+14706))
	(*(*Method)(unsafe.Pointer(bp + 1408))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1408 + 8)) = __ccgo_fp(prim_num_log)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol88, *(*Method)(unsafe.Pointer(bp + 1408)))
	symbol89 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14710, libc.Xstrlen(tls, __ccgo_ts+14710))
	(*(*Method)(unsafe.Pointer(bp + 1424))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1424 + 8)) = __ccgo_fp(prim_num_log2)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol89, *(*Method)(unsafe.Pointer(bp + 1424)))
	symbol90 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14715, libc.Xstrlen(tls, __ccgo_ts+14715))
	(*(*Method)(unsafe.Pointer(bp + 1440))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1440 + 8)) = __ccgo_fp(prim_num_exp)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol90, *(*Method)(unsafe.Pointer(bp + 1440)))
	symbol91 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14719, libc.Xstrlen(tls, __ccgo_ts+14719))
	(*(*Method)(unsafe.Pointer(bp + 1456))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1456 + 8)) = __ccgo_fp(prim_num_mod)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol91, *(*Method)(unsafe.Pointer(bp + 1456)))
	symbol92 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+31, libc.Xstrlen(tls, __ccgo_ts+31))
	(*(*Method)(unsafe.Pointer(bp + 1472))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1472 + 8)) = __ccgo_fp(prim_num_bitwiseNot)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol92, *(*Method)(unsafe.Pointer(bp + 1472)))
	symbol93 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14724, libc.Xstrlen(tls, __ccgo_ts+14724))
	(*(*Method)(unsafe.Pointer(bp + 1488))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1488 + 8)) = __ccgo_fp(prim_num_dotDot)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol93, *(*Method)(unsafe.Pointer(bp + 1488)))
	symbol94 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14730, libc.Xstrlen(tls, __ccgo_ts+14730))
	(*(*Method)(unsafe.Pointer(bp + 1504))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1504 + 8)) = __ccgo_fp(prim_num_dotDotDot)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol94, *(*Method)(unsafe.Pointer(bp + 1504)))
	symbol95 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14737, libc.Xstrlen(tls, __ccgo_ts+14737))
	(*(*Method)(unsafe.Pointer(bp + 1520))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1520 + 8)) = __ccgo_fp(prim_num_atan2)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol95, *(*Method)(unsafe.Pointer(bp + 1520)))
	symbol96 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14745, libc.Xstrlen(tls, __ccgo_ts+14745))
	(*(*Method)(unsafe.Pointer(bp + 1536))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1536 + 8)) = __ccgo_fp(prim_num_pow)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol96, *(*Method)(unsafe.Pointer(bp + 1536)))
	symbol97 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14752, libc.Xstrlen(tls, __ccgo_ts+14752))
	(*(*Method)(unsafe.Pointer(bp + 1552))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1552 + 8)) = __ccgo_fp(prim_num_fraction)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol97, *(*Method)(unsafe.Pointer(bp + 1552)))
	symbol98 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14761, libc.Xstrlen(tls, __ccgo_ts+14761))
	(*(*Method)(unsafe.Pointer(bp + 1568))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1568 + 8)) = __ccgo_fp(prim_num_isInfinity)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol98, *(*Method)(unsafe.Pointer(bp + 1568)))
	symbol99 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14772, libc.Xstrlen(tls, __ccgo_ts+14772))
	(*(*Method)(unsafe.Pointer(bp + 1584))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1584 + 8)) = __ccgo_fp(prim_num_isInteger)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol99, *(*Method)(unsafe.Pointer(bp + 1584)))
	symbol100 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14782, libc.Xstrlen(tls, __ccgo_ts+14782))
	(*(*Method)(unsafe.Pointer(bp + 1600))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1600 + 8)) = __ccgo_fp(prim_num_isNan)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol100, *(*Method)(unsafe.Pointer(bp + 1600)))
	symbol101 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14788, libc.Xstrlen(tls, __ccgo_ts+14788))
	(*(*Method)(unsafe.Pointer(bp + 1616))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1616 + 8)) = __ccgo_fp(prim_num_sign)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol101, *(*Method)(unsafe.Pointer(bp + 1616)))
	symbol102 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13879, libc.Xstrlen(tls, __ccgo_ts+13879))
	(*(*Method)(unsafe.Pointer(bp + 1632))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1632 + 8)) = __ccgo_fp(prim_num_toString)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol102, *(*Method)(unsafe.Pointer(bp + 1632)))
	symbol103 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14793, libc.Xstrlen(tls, __ccgo_ts+14793))
	(*(*Method)(unsafe.Pointer(bp + 1648))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1648 + 8)) = __ccgo_fp(prim_num_truncate)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol103, *(*Method)(unsafe.Pointer(bp + 1648)))
	// These are defined just so that 0 and -0 are equal, which is specified by
	// IEEE 754 even though they have different bit representations.
	symbol104 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13861, libc.Xstrlen(tls, __ccgo_ts+13861))
	(*(*Method)(unsafe.Pointer(bp + 1664))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1664 + 8)) = __ccgo_fp(prim_num_eqeq)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol104, *(*Method)(unsafe.Pointer(bp + 1664)))
	symbol105 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13867, libc.Xstrlen(tls, __ccgo_ts+13867))
	(*(*Method)(unsafe.Pointer(bp + 1680))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1680 + 8)) = __ccgo_fp(prim_num_bangeq)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FnumClass, symbol105, *(*Method)(unsafe.Pointer(bp + 1680)))
	(*WrenVM)(unsafe.Pointer(vm)).FstringClass = uintptr(XwrenFindVariable(tls, vm, coreModule, __ccgo_ts+14802) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	symbol106 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14809, libc.Xstrlen(tls, __ccgo_ts+14809))
	(*(*Method)(unsafe.Pointer(bp + 1696))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1696 + 8)) = __ccgo_fp(prim_string_fromCodePoint)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FstringClass)).Fobj.FclassObj, symbol106, *(*Method)(unsafe.Pointer(bp + 1696)))
	symbol107 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14826, libc.Xstrlen(tls, __ccgo_ts+14826))
	(*(*Method)(unsafe.Pointer(bp + 1712))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1712 + 8)) = __ccgo_fp(prim_string_fromByte)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FstringClass)).Fobj.FclassObj, symbol107, *(*Method)(unsafe.Pointer(bp + 1712)))
	symbol108 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14559, libc.Xstrlen(tls, __ccgo_ts+14559))
	(*(*Method)(unsafe.Pointer(bp + 1728))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1728 + 8)) = __ccgo_fp(prim_string_plus)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FstringClass, symbol108, *(*Method)(unsafe.Pointer(bp + 1728)))
	symbol109 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14838, libc.Xstrlen(tls, __ccgo_ts+14838))
	(*(*Method)(unsafe.Pointer(bp + 1744))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1744 + 8)) = __ccgo_fp(prim_string_subscript)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FstringClass, symbol109, *(*Method)(unsafe.Pointer(bp + 1744)))
	symbol110 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14842, libc.Xstrlen(tls, __ccgo_ts+14842))
	(*(*Method)(unsafe.Pointer(bp + 1760))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1760 + 8)) = __ccgo_fp(prim_string_byteAt)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FstringClass, symbol110, *(*Method)(unsafe.Pointer(bp + 1760)))
	symbol111 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14853, libc.Xstrlen(tls, __ccgo_ts+14853))
	(*(*Method)(unsafe.Pointer(bp + 1776))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1776 + 8)) = __ccgo_fp(prim_string_byteCount)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FstringClass, symbol111, *(*Method)(unsafe.Pointer(bp + 1776)))
	symbol112 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14864, libc.Xstrlen(tls, __ccgo_ts+14864))
	(*(*Method)(unsafe.Pointer(bp + 1792))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1792 + 8)) = __ccgo_fp(prim_string_codePointAt)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FstringClass, symbol112, *(*Method)(unsafe.Pointer(bp + 1792)))
	symbol113 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14880, libc.Xstrlen(tls, __ccgo_ts+14880))
	(*(*Method)(unsafe.Pointer(bp + 1808))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1808 + 8)) = __ccgo_fp(prim_string_contains)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FstringClass, symbol113, *(*Method)(unsafe.Pointer(bp + 1808)))
	symbol114 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14892, libc.Xstrlen(tls, __ccgo_ts+14892))
	(*(*Method)(unsafe.Pointer(bp + 1824))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1824 + 8)) = __ccgo_fp(prim_string_endsWith)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FstringClass, symbol114, *(*Method)(unsafe.Pointer(bp + 1824)))
	symbol115 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14904, libc.Xstrlen(tls, __ccgo_ts+14904))
	(*(*Method)(unsafe.Pointer(bp + 1840))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1840 + 8)) = __ccgo_fp(prim_string_indexOf1)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FstringClass, symbol115, *(*Method)(unsafe.Pointer(bp + 1840)))
	symbol116 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14915, libc.Xstrlen(tls, __ccgo_ts+14915))
	(*(*Method)(unsafe.Pointer(bp + 1856))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1856 + 8)) = __ccgo_fp(prim_string_indexOf2)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FstringClass, symbol116, *(*Method)(unsafe.Pointer(bp + 1856)))
	symbol117 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+2510, libc.Xstrlen(tls, __ccgo_ts+2510))
	(*(*Method)(unsafe.Pointer(bp + 1872))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1872 + 8)) = __ccgo_fp(prim_string_iterate)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FstringClass, symbol117, *(*Method)(unsafe.Pointer(bp + 1872)))
	symbol118 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14928, libc.Xstrlen(tls, __ccgo_ts+14928))
	(*(*Method)(unsafe.Pointer(bp + 1888))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1888 + 8)) = __ccgo_fp(prim_string_iterateByte)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FstringClass, symbol118, *(*Method)(unsafe.Pointer(bp + 1888)))
	symbol119 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+2521, libc.Xstrlen(tls, __ccgo_ts+2521))
	(*(*Method)(unsafe.Pointer(bp + 1904))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1904 + 8)) = __ccgo_fp(prim_string_iteratorValue)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FstringClass, symbol119, *(*Method)(unsafe.Pointer(bp + 1904)))
	symbol120 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14944, libc.Xstrlen(tls, __ccgo_ts+14944))
	(*(*Method)(unsafe.Pointer(bp + 1920))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1920 + 8)) = __ccgo_fp(prim_string_startsWith)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FstringClass, symbol120, *(*Method)(unsafe.Pointer(bp + 1920)))
	symbol121 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13879, libc.Xstrlen(tls, __ccgo_ts+13879))
	(*(*Method)(unsafe.Pointer(bp + 1936))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1936 + 8)) = __ccgo_fp(prim_string_toString)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FstringClass, symbol121, *(*Method)(unsafe.Pointer(bp + 1936)))
	(*WrenVM)(unsafe.Pointer(vm)).FlistClass = uintptr(XwrenFindVariable(tls, vm, coreModule, __ccgo_ts+1362) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	symbol122 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14958, libc.Xstrlen(tls, __ccgo_ts+14958))
	(*(*Method)(unsafe.Pointer(bp + 1952))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1952 + 8)) = __ccgo_fp(prim_list_filled)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FlistClass)).Fobj.FclassObj, symbol122, *(*Method)(unsafe.Pointer(bp + 1952)))
	symbol123 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+1367, libc.Xstrlen(tls, __ccgo_ts+1367))
	(*(*Method)(unsafe.Pointer(bp + 1968))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1968 + 8)) = __ccgo_fp(prim_list_new)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FlistClass)).Fobj.FclassObj, symbol123, *(*Method)(unsafe.Pointer(bp + 1968)))
	symbol124 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14838, libc.Xstrlen(tls, __ccgo_ts+14838))
	(*(*Method)(unsafe.Pointer(bp + 1984))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 1984 + 8)) = __ccgo_fp(prim_list_subscript)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FlistClass, symbol124, *(*Method)(unsafe.Pointer(bp + 1984)))
	symbol125 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14970, libc.Xstrlen(tls, __ccgo_ts+14970))
	(*(*Method)(unsafe.Pointer(bp + 2000))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2000 + 8)) = __ccgo_fp(prim_list_subscriptSetter)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FlistClass, symbol125, *(*Method)(unsafe.Pointer(bp + 2000)))
	symbol126 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14978, libc.Xstrlen(tls, __ccgo_ts+14978))
	(*(*Method)(unsafe.Pointer(bp + 2016))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2016 + 8)) = __ccgo_fp(prim_list_add)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FlistClass, symbol126, *(*Method)(unsafe.Pointer(bp + 2016)))
	symbol127 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+1373, libc.Xstrlen(tls, __ccgo_ts+1373))
	(*(*Method)(unsafe.Pointer(bp + 2032))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2032 + 8)) = __ccgo_fp(prim_list_addCore)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FlistClass, symbol127, *(*Method)(unsafe.Pointer(bp + 2032)))
	symbol128 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14985, libc.Xstrlen(tls, __ccgo_ts+14985))
	(*(*Method)(unsafe.Pointer(bp + 2048))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2048 + 8)) = __ccgo_fp(prim_list_clear)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FlistClass, symbol128, *(*Method)(unsafe.Pointer(bp + 2048)))
	symbol129 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14993, libc.Xstrlen(tls, __ccgo_ts+14993))
	(*(*Method)(unsafe.Pointer(bp + 2064))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2064 + 8)) = __ccgo_fp(prim_list_count)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FlistClass, symbol129, *(*Method)(unsafe.Pointer(bp + 2064)))
	symbol130 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14999, libc.Xstrlen(tls, __ccgo_ts+14999))
	(*(*Method)(unsafe.Pointer(bp + 2080))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2080 + 8)) = __ccgo_fp(prim_list_insert)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FlistClass, symbol130, *(*Method)(unsafe.Pointer(bp + 2080)))
	symbol131 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+2510, libc.Xstrlen(tls, __ccgo_ts+2510))
	(*(*Method)(unsafe.Pointer(bp + 2096))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2096 + 8)) = __ccgo_fp(prim_list_iterate)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FlistClass, symbol131, *(*Method)(unsafe.Pointer(bp + 2096)))
	symbol132 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+2521, libc.Xstrlen(tls, __ccgo_ts+2521))
	(*(*Method)(unsafe.Pointer(bp + 2112))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2112 + 8)) = __ccgo_fp(prim_list_iteratorValue)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FlistClass, symbol132, *(*Method)(unsafe.Pointer(bp + 2112)))
	symbol133 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15011, libc.Xstrlen(tls, __ccgo_ts+15011))
	(*(*Method)(unsafe.Pointer(bp + 2128))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2128 + 8)) = __ccgo_fp(prim_list_removeAt)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FlistClass, symbol133, *(*Method)(unsafe.Pointer(bp + 2128)))
	symbol134 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15023, libc.Xstrlen(tls, __ccgo_ts+15023))
	(*(*Method)(unsafe.Pointer(bp + 2144))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2144 + 8)) = __ccgo_fp(prim_list_removeValue)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FlistClass, symbol134, *(*Method)(unsafe.Pointer(bp + 2144)))
	symbol135 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14904, libc.Xstrlen(tls, __ccgo_ts+14904))
	(*(*Method)(unsafe.Pointer(bp + 2160))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2160 + 8)) = __ccgo_fp(prim_list_indexOf)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FlistClass, symbol135, *(*Method)(unsafe.Pointer(bp + 2160)))
	symbol136 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15033, libc.Xstrlen(tls, __ccgo_ts+15033))
	(*(*Method)(unsafe.Pointer(bp + 2176))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2176 + 8)) = __ccgo_fp(prim_list_swap)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FlistClass, symbol136, *(*Method)(unsafe.Pointer(bp + 2176)))
	(*WrenVM)(unsafe.Pointer(vm)).FmapClass = uintptr(XwrenFindVariable(tls, vm, coreModule, __ccgo_ts+1417) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	symbol137 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+1367, libc.Xstrlen(tls, __ccgo_ts+1367))
	(*(*Method)(unsafe.Pointer(bp + 2192))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2192 + 8)) = __ccgo_fp(prim_map_new)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FmapClass)).Fobj.FclassObj, symbol137, *(*Method)(unsafe.Pointer(bp + 2192)))
	symbol138 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14838, libc.Xstrlen(tls, __ccgo_ts+14838))
	(*(*Method)(unsafe.Pointer(bp + 2208))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2208 + 8)) = __ccgo_fp(prim_map_subscript)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FmapClass, symbol138, *(*Method)(unsafe.Pointer(bp + 2208)))
	symbol139 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14970, libc.Xstrlen(tls, __ccgo_ts+14970))
	(*(*Method)(unsafe.Pointer(bp + 2224))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2224 + 8)) = __ccgo_fp(prim_map_subscriptSetter)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FmapClass, symbol139, *(*Method)(unsafe.Pointer(bp + 2224)))
	symbol140 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+1447, libc.Xstrlen(tls, __ccgo_ts+1447))
	(*(*Method)(unsafe.Pointer(bp + 2240))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2240 + 8)) = __ccgo_fp(prim_map_addCore)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FmapClass, symbol140, *(*Method)(unsafe.Pointer(bp + 2240)))
	symbol141 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14985, libc.Xstrlen(tls, __ccgo_ts+14985))
	(*(*Method)(unsafe.Pointer(bp + 2256))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2256 + 8)) = __ccgo_fp(prim_map_clear)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FmapClass, symbol141, *(*Method)(unsafe.Pointer(bp + 2256)))
	symbol142 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15043, libc.Xstrlen(tls, __ccgo_ts+15043))
	(*(*Method)(unsafe.Pointer(bp + 2272))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2272 + 8)) = __ccgo_fp(prim_map_containsKey)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FmapClass, symbol142, *(*Method)(unsafe.Pointer(bp + 2272)))
	symbol143 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+14993, libc.Xstrlen(tls, __ccgo_ts+14993))
	(*(*Method)(unsafe.Pointer(bp + 2288))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2288 + 8)) = __ccgo_fp(prim_map_count)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FmapClass, symbol143, *(*Method)(unsafe.Pointer(bp + 2288)))
	symbol144 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15023, libc.Xstrlen(tls, __ccgo_ts+15023))
	(*(*Method)(unsafe.Pointer(bp + 2304))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2304 + 8)) = __ccgo_fp(prim_map_remove)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FmapClass, symbol144, *(*Method)(unsafe.Pointer(bp + 2304)))
	symbol145 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+2510, libc.Xstrlen(tls, __ccgo_ts+2510))
	(*(*Method)(unsafe.Pointer(bp + 2320))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2320 + 8)) = __ccgo_fp(prim_map_iterate)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FmapClass, symbol145, *(*Method)(unsafe.Pointer(bp + 2320)))
	symbol146 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15058, libc.Xstrlen(tls, __ccgo_ts+15058))
	(*(*Method)(unsafe.Pointer(bp + 2336))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2336 + 8)) = __ccgo_fp(prim_map_keyIteratorValue)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FmapClass, symbol146, *(*Method)(unsafe.Pointer(bp + 2336)))
	symbol147 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15079, libc.Xstrlen(tls, __ccgo_ts+15079))
	(*(*Method)(unsafe.Pointer(bp + 2352))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2352 + 8)) = __ccgo_fp(prim_map_valueIteratorValue)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FmapClass, symbol147, *(*Method)(unsafe.Pointer(bp + 2352)))
	(*WrenVM)(unsafe.Pointer(vm)).FrangeClass = uintptr(XwrenFindVariable(tls, vm, coreModule, __ccgo_ts+15102) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	symbol148 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15108, libc.Xstrlen(tls, __ccgo_ts+15108))
	(*(*Method)(unsafe.Pointer(bp + 2368))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2368 + 8)) = __ccgo_fp(prim_range_from)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FrangeClass, symbol148, *(*Method)(unsafe.Pointer(bp + 2368)))
	symbol149 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15113, libc.Xstrlen(tls, __ccgo_ts+15113))
	(*(*Method)(unsafe.Pointer(bp + 2384))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2384 + 8)) = __ccgo_fp(prim_range_to)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FrangeClass, symbol149, *(*Method)(unsafe.Pointer(bp + 2384)))
	symbol150 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15116, libc.Xstrlen(tls, __ccgo_ts+15116))
	(*(*Method)(unsafe.Pointer(bp + 2400))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2400 + 8)) = __ccgo_fp(prim_range_min)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FrangeClass, symbol150, *(*Method)(unsafe.Pointer(bp + 2400)))
	symbol151 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15120, libc.Xstrlen(tls, __ccgo_ts+15120))
	(*(*Method)(unsafe.Pointer(bp + 2416))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2416 + 8)) = __ccgo_fp(prim_range_max)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FrangeClass, symbol151, *(*Method)(unsafe.Pointer(bp + 2416)))
	symbol152 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15124, libc.Xstrlen(tls, __ccgo_ts+15124))
	(*(*Method)(unsafe.Pointer(bp + 2432))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2432 + 8)) = __ccgo_fp(prim_range_isInclusive)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FrangeClass, symbol152, *(*Method)(unsafe.Pointer(bp + 2432)))
	symbol153 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+2510, libc.Xstrlen(tls, __ccgo_ts+2510))
	(*(*Method)(unsafe.Pointer(bp + 2448))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2448 + 8)) = __ccgo_fp(prim_range_iterate)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FrangeClass, symbol153, *(*Method)(unsafe.Pointer(bp + 2448)))
	symbol154 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+2521, libc.Xstrlen(tls, __ccgo_ts+2521))
	(*(*Method)(unsafe.Pointer(bp + 2464))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2464 + 8)) = __ccgo_fp(prim_range_iteratorValue)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FrangeClass, symbol154, *(*Method)(unsafe.Pointer(bp + 2464)))
	symbol155 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+13879, libc.Xstrlen(tls, __ccgo_ts+13879))
	(*(*Method)(unsafe.Pointer(bp + 2480))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2480 + 8)) = __ccgo_fp(prim_range_toString)
	XwrenBindMethod(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FrangeClass, symbol155, *(*Method)(unsafe.Pointer(bp + 2480)))
	systemClass = uintptr(XwrenFindVariable(tls, vm, coreModule, __ccgo_ts+15136) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	symbol156 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15143, libc.Xstrlen(tls, __ccgo_ts+15143))
	(*(*Method)(unsafe.Pointer(bp + 2496))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2496 + 8)) = __ccgo_fp(prim_system_clock)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer(systemClass)).Fobj.FclassObj, symbol156, *(*Method)(unsafe.Pointer(bp + 2496)))
	symbol157 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15149, libc.Xstrlen(tls, __ccgo_ts+15149))
	(*(*Method)(unsafe.Pointer(bp + 2512))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2512 + 8)) = __ccgo_fp(prim_system_gc)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer(systemClass)).Fobj.FclassObj, symbol157, *(*Method)(unsafe.Pointer(bp + 2512)))
	symbol158 = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+15154, libc.Xstrlen(tls, __ccgo_ts+15154))
	(*(*Method)(unsafe.Pointer(bp + 2528))).Ftype1 = int32(METHOD_PRIMITIVE)
	*(*Primitive)(unsafe.Pointer(bp + 2528 + 8)) = __ccgo_fp(prim_system_writeString)
	XwrenBindMethod(tls, vm, (*ObjClass)(unsafe.Pointer(systemClass)).Fobj.FclassObj, symbol158, *(*Method)(unsafe.Pointer(bp + 2528)))
	// While bootstrapping the core types and running the core module, a number
	// of string objects have been created, many of which were instantiated
	// before stringClass was stored in the VM. Some of them *must* be created
	// first -- the ObjClass for string itself has a reference to the ObjString
	// for its name.
	//
	// These all currently have a NULL classObj pointer, so go back and assign
	// them now that the string class is known.
	obj = (*WrenVM)(unsafe.Pointer(vm)).Ffirst
	for {
		if !(obj != libc.UintptrFromInt32(0)) {
			break
		}
		if (*Obj)(unsafe.Pointer(obj)).Ftype1 == int32(OBJ_STRING) {
			(*Obj)(unsafe.Pointer(obj)).FclassObj = (*WrenVM)(unsafe.Pointer(vm)).FstringClass
		}
		goto _1
	_1:
		;
		obj = (*Obj)(unsafe.Pointer(obj)).Fnext
	}
}

const UINT32_MAX2 = "0xffffffffu"

func __FLOAT_BITS2(tls *libc.TLS, __f float32) (r uint32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint32
		F__f float32
	}
	*(*float32)(unsafe.Pointer(bp)) = __f
	return *(*uint32)(unsafe.Pointer(bp))
}

func __DOUBLE_BITS2(tls *libc.TLS, __f float64) (r uint64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint64
		F__f float64
	}
	*(*float64)(unsafe.Pointer(bp)) = __f
	return *(*uint64)(unsafe.Pointer(bp))
}

func __islessf2(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS2(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS2(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __isless2(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS2(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS2(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessl2(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS2(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS2(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessequalf2(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS2(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS2(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequal2(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS2(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS2(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequall2(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS2(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS2(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessgreaterf2(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS2(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS2(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreater2(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS2(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS2(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreaterl2(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS2(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS2(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __isgreaterf2(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS2(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS2(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreater2(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS2(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS2(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterl2(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS2(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS2(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterequalf2(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS2(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS2(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequal2(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS2(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS2(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequall2(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS2(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS2(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func wrenDoubleFromBits2(tls *libc.TLS, bits uint64_t) (r float64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*uint64_t)(unsafe.Pointer(bp)) = bits
	return *(*float64)(unsafe.Pointer(bp))
}

func wrenDoubleToBits2(tls *libc.TLS, num float64) (r uint64_t) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*float64)(unsafe.Pointer(bp)) = num
	return *(*uint64_t)(unsafe.Pointer(bp))
}

func wrenAppendCallFrame2(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, stackStart uintptr) {
	var frame, v2 uintptr
	var v1 int32
	_, _, _ = frame, v1, v2
	v2 = fiber + 56
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2))++
	frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr(v1)*24
	(*CallFrame)(unsafe.Pointer(frame)).FstackStart = stackStart
	(*CallFrame)(unsafe.Pointer(frame)).Fclosure = closure
	(*CallFrame)(unsafe.Pointer(frame)).Fip = (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).Fcode.Fdata
}

func wrenHasError2(tls *libc.TLS, fiber uintptr) (r uint8) {
	return libc.BoolUint8(!((*ObjFiber)(unsafe.Pointer(fiber)).Ferror1 == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))))
}

func wrenStringEqualsCString2(tls *libc.TLS, a uintptr, b uintptr, length size_t) (r uint8) {
	return libc.BoolUint8(uint64((*ObjString)(unsafe.Pointer(a)).Flength) == length && libc.Xmemcmp(tls, a+32, b, length) == 0)
}

func wrenValuesSame2(tls *libc.TLS, a Value, b Value) (r uint8) {
	return libc.BoolUint8(a == b)
}

func wrenIsBool2(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)))
}

func wrenIsObjType2(tls *libc.TLS, value Value, type1 ObjType) (r uint8) {
	return libc.BoolUint8(value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) && (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Ftype1 == type1)
}

func wrenObjectToValue2(tls *libc.TLS, obj uintptr) (r Value) {
	return libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000) | uint64(obj)
}

func wrenValueToNum2(tls *libc.TLS, value Value) (r float64) {
	return wrenDoubleFromBits2(tls, value)
}

func wrenNumToValue2(tls *libc.TLS, num float64) (r Value) {
	return wrenDoubleToBits2(tls, num)
}

func wrenMapIsValidKey2(tls *libc.TLS, arg Value) (r uint8) {
	return libc.BoolUint8(wrenIsBool2(tls, arg) != 0 || wrenIsObjType2(tls, arg, int32(OBJ_CLASS)) != 0 || arg == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) || arg&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) || wrenIsObjType2(tls, arg, int32(OBJ_RANGE)) != 0 || wrenIsObjType2(tls, arg, int32(OBJ_STRING)) != 0)
}

func wrenCallFunction2(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, numArgs int32) {
	var max, needed, stackSize int32
	_, _, _ = max, needed, stackSize
	if (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames+int32(1) > (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity {
		max = (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity * int32(2)
		(*ObjFiber)(unsafe.Pointer(fiber)).Fframes = XwrenReallocate(tls, vm, (*ObjFiber)(unsafe.Pointer(fiber)).Fframes, uint64(24)*libc.Uint64FromInt32((*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity), uint64(24)*libc.Uint64FromInt32(max))
		(*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity = max
	}
	stackSize = int32((int64((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop) - int64((*ObjFiber)(unsafe.Pointer(fiber)).Fstack)) / 8)
	needed = stackSize + (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).FmaxSlots
	XwrenEnsureStack(tls, vm, fiber, needed)
	wrenAppendCallFrame2(tls, vm, fiber, closure, (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop-uintptr(numArgs)*8)
}

func wrenGetClassInline2(tls *libc.TLS, vm uintptr, value Value) (r uintptr) {
	if value&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	}
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		return (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).FclassObj
	}
	switch libc.Int32FromUint64(value & libc.Uint64FromInt32(libc.Int32FromInt32(MASK_TAG))) {
	case int32(TAG_FALSE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case TAG_NAN:
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	case int32(TAG_NULL):
		return (*WrenVM)(unsafe.Pointer(vm)).FnullClass
	case int32(TAG_TRUE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case int32(TAG_UNDEFINED):
		libc.X__builtin_unreachable(tls)
	}
	libc.X__builtin_unreachable(tls)
	return libc.UintptrFromInt32(0)
}

func wrenIsLocalName2(tls *libc.TLS, name uintptr) (r uint8) {
	return libc.BoolUint8(libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) >= int32('a') && libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) <= int32('z'))
}

func wrenIsFalsyValue2(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)))
}

func XwrenDebugPrintStackTrace(tls *libc.TLS, vm uintptr) {
	var fiber, fn, frame uintptr
	var i, line int32
	_, _, _, _, _ = fiber, fn, frame, i, line
	// Bail if the host doesn't enable printing errors.
	if (*WrenVM)(unsafe.Pointer(vm)).Fconfig.FerrorFn == libc.UintptrFromInt32(0) {
		return
	}
	fiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
	if wrenIsObjType2(tls, (*ObjFiber)(unsafe.Pointer(fiber)).Ferror1, int32(OBJ_STRING)) != 0 {
		(*(*func(*libc.TLS, uintptr, WrenErrorType, uintptr, int32, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*WrenVM)(unsafe.Pointer(vm)).Fconfig.FerrorFn})))(tls, vm, int32(WREN_ERROR_RUNTIME), libc.UintptrFromInt32(0), -int32(1), uintptr((*ObjFiber)(unsafe.Pointer(fiber)).Ferror1 & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000)))+32)
	} else {
		// TODO: Print something a little useful here. Maybe the name of the error's
		// class?
		(*(*func(*libc.TLS, uintptr, WrenErrorType, uintptr, int32, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*WrenVM)(unsafe.Pointer(vm)).Fconfig.FerrorFn})))(tls, vm, int32(WREN_ERROR_RUNTIME), libc.UintptrFromInt32(0), -int32(1), __ccgo_ts+15170)
	}
	i = (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames - int32(1)
	for {
		if !(i >= 0) {
			break
		}
		frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr(i)*24
		fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
		// Skip over stub functions for calling methods from the C API.
		if (*ObjFn)(unsafe.Pointer(fn)).Fmodule == libc.UintptrFromInt32(0) {
			goto _1
		}
		// The built-in core module has no name. We explicitly omit it from stack
		// traces since we don't want to highlight to a user the implementation
		// detail of what part of the core module is written in C and what is Wren.
		if (*ObjModule)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fmodule)).Fname == libc.UintptrFromInt32(0) {
			goto _1
		}
		// -1 because IP has advanced past the instruction that it just executed.
		line = *(*int32)(unsafe.Pointer((*FnDebug)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fdebug)).FsourceLines.Fdata + uintptr(int64((*CallFrame)(unsafe.Pointer(frame)).Fip)-int64((*ObjFn)(unsafe.Pointer(fn)).Fcode.Fdata)-int64(1))*4))
		(*(*func(*libc.TLS, uintptr, WrenErrorType, uintptr, int32, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*WrenVM)(unsafe.Pointer(vm)).Fconfig.FerrorFn})))(tls, vm, int32(WREN_ERROR_STACK_TRACE), (*ObjModule)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fmodule)).Fname+32, line, (*FnDebug)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fdebug)).Fname)
		goto _1
	_1:
		;
		i--
	}
}

func dumpObject(tls *libc.TLS, obj uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	switch (*Obj)(unsafe.Pointer(obj)).Ftype1 {
	case int32(OBJ_CLASS):
		libc.Xprintf(tls, __ccgo_ts+15185, libc.VaList(bp+8, (*ObjClass)(unsafe.Pointer(obj)).Fname+32, obj))
	case int32(OBJ_CLOSURE):
		libc.Xprintf(tls, __ccgo_ts+15199, libc.VaList(bp+8, obj))
	case int32(OBJ_FIBER):
		libc.Xprintf(tls, __ccgo_ts+15212, libc.VaList(bp+8, obj))
	case int32(OBJ_FN):
		libc.Xprintf(tls, __ccgo_ts+15223, libc.VaList(bp+8, obj))
	case int32(OBJ_FOREIGN):
		libc.Xprintf(tls, __ccgo_ts+15231, libc.VaList(bp+8, obj))
	case int32(OBJ_INSTANCE):
		libc.Xprintf(tls, __ccgo_ts+15244, libc.VaList(bp+8, obj))
	case int32(OBJ_LIST):
		libc.Xprintf(tls, __ccgo_ts+15258, libc.VaList(bp+8, obj))
	case int32(OBJ_MAP):
		libc.Xprintf(tls, __ccgo_ts+15268, libc.VaList(bp+8, obj))
	case int32(OBJ_MODULE):
		libc.Xprintf(tls, __ccgo_ts+15277, libc.VaList(bp+8, obj))
	case int32(OBJ_RANGE):
		libc.Xprintf(tls, __ccgo_ts+15289, libc.VaList(bp+8, obj))
	case int32(OBJ_STRING):
		libc.Xprintf(tls, __ccgo_ts+15300, libc.VaList(bp+8, obj+32))
	case int32(OBJ_UPVALUE):
		libc.Xprintf(tls, __ccgo_ts+15303, libc.VaList(bp+8, obj))
	default:
		libc.Xprintf(tls, __ccgo_ts+15316, libc.VaList(bp+8, (*Obj)(unsafe.Pointer(obj)).Ftype1))
		break
	}
}

func XwrenDumpValue(tls *libc.TLS, value Value) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	if value&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
		libc.Xprintf(tls, __ccgo_ts+15336, libc.VaList(bp+8, wrenValueToNum2(tls, value)))
	} else {
		if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
			dumpObject(tls, uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
		} else {
			switch libc.Int32FromUint64(value & libc.Uint64FromInt32(libc.Int32FromInt32(MASK_TAG))) {
			case int32(TAG_FALSE):
				libc.Xprintf(tls, __ccgo_ts+236, 0)
			case TAG_NAN:
				libc.Xprintf(tls, __ccgo_ts+15342, 0)
			case int32(TAG_NULL):
				libc.Xprintf(tls, __ccgo_ts+270, 0)
			case int32(TAG_TRUE):
				libc.Xprintf(tls, __ccgo_ts+295, 0)
			case int32(TAG_UNDEFINED):
				libc.X__builtin_unreachable(tls)
			}
		}
	}
}

func dumpInstruction(tls *libc.TLS, vm uintptr, fn uintptr, i int32, lastLine uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var bytecode, loadedFn, v13 uintptr
	var code Code
	var constant, constant1, index, isLocal, j, line, name, numArgs, numArgs1, numFields, offset, offset1, offset2, offset3, offset4, slot, slot1, start, superclass, symbol, symbol1, symbol2, symbol3, variable, v1, v11, v12, v14, v2, v3, v4, v5, v6, v7, v8, v9 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bytecode, code, constant, constant1, index, isLocal, j, line, loadedFn, name, numArgs, numArgs1, numFields, offset, offset1, offset2, offset3, offset4, slot, slot1, start, superclass, symbol, symbol1, symbol2, symbol3, variable, v1, v11, v12, v13, v14, v2, v3, v4, v5, v6, v7, v8, v9
	start = i
	bytecode = (*ObjFn)(unsafe.Pointer(fn)).Fcode.Fdata
	code = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i))))
	line = *(*int32)(unsafe.Pointer((*FnDebug)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fdebug)).FsourceLines.Fdata + uintptr(i)*4))
	if lastLine == libc.UintptrFromInt32(0) || *(*int32)(unsafe.Pointer(lastLine)) != line {
		libc.Xprintf(tls, __ccgo_ts+15346, libc.VaList(bp+8, line))
		if lastLine != libc.UintptrFromInt32(0) {
			*(*int32)(unsafe.Pointer(lastLine)) = line
		}
	} else {
		libc.Xprintf(tls, __ccgo_ts+15351, 0)
	}
	v1 = i
	i++
	libc.Xprintf(tls, __ccgo_ts+15357, libc.VaList(bp+8, v1))
	switch code {
	case int32(CODE_CONSTANT):
		i += int32(2)
		constant = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15365, libc.VaList(bp+8, __ccgo_ts+15377, constant))
		XwrenDumpValue(tls, *(*Value)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fconstants.Fdata + uintptr(constant)*8)))
		libc.Xprintf(tls, __ccgo_ts+15386, 0)
	case int32(CODE_NULL):
		libc.Xprintf(tls, __ccgo_ts+15389, 0)
	case int32(CODE_FALSE):
		libc.Xprintf(tls, __ccgo_ts+15395, 0)
	case int32(CODE_TRUE):
		libc.Xprintf(tls, __ccgo_ts+15402, 0)
	case int32(CODE_LOAD_LOCAL_0):
		libc.Xprintf(tls, __ccgo_ts+15408, 0)
	case int32(CODE_LOAD_LOCAL_1):
		libc.Xprintf(tls, __ccgo_ts+15422, 0)
	case int32(CODE_LOAD_LOCAL_2):
		libc.Xprintf(tls, __ccgo_ts+15436, 0)
	case int32(CODE_LOAD_LOCAL_3):
		libc.Xprintf(tls, __ccgo_ts+15450, 0)
	case int32(CODE_LOAD_LOCAL_4):
		libc.Xprintf(tls, __ccgo_ts+15464, 0)
	case int32(CODE_LOAD_LOCAL_5):
		libc.Xprintf(tls, __ccgo_ts+15478, 0)
	case int32(CODE_LOAD_LOCAL_6):
		libc.Xprintf(tls, __ccgo_ts+15492, 0)
	case int32(CODE_LOAD_LOCAL_7):
		libc.Xprintf(tls, __ccgo_ts+15506, 0)
	case int32(CODE_LOAD_LOCAL_8):
		libc.Xprintf(tls, __ccgo_ts+15520, 0)
	case int32(CODE_LOAD_LOCAL):
		v2 = i
		i++
		libc.Xprintf(tls, __ccgo_ts+15534, libc.VaList(bp+8, __ccgo_ts+15545, libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(v2))))))
	case int32(CODE_STORE_LOCAL):
		v3 = i
		i++
		libc.Xprintf(tls, __ccgo_ts+15534, libc.VaList(bp+8, __ccgo_ts+15556, libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(v3))))))
	case int32(CODE_LOAD_UPVALUE):
		v4 = i
		i++
		libc.Xprintf(tls, __ccgo_ts+15534, libc.VaList(bp+8, __ccgo_ts+15568, libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(v4))))))
	case int32(CODE_STORE_UPVALUE):
		v5 = i
		i++
		libc.Xprintf(tls, __ccgo_ts+15534, libc.VaList(bp+8, __ccgo_ts+15581, libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(v5))))))
	case int32(CODE_LOAD_MODULE_VAR):
		i += int32(2)
		slot = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15595, libc.VaList(bp+8, __ccgo_ts+15611, slot, *(*uintptr)(unsafe.Pointer((*ObjModule)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fmodule)).FvariableNames.Fdata + uintptr(slot)*8))+32))
	case int32(CODE_STORE_MODULE_VAR):
		i += int32(2)
		slot1 = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15595, libc.VaList(bp+8, __ccgo_ts+15627, slot1, *(*uintptr)(unsafe.Pointer((*ObjModule)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fmodule)).FvariableNames.Fdata + uintptr(slot1)*8))+32))
	case int32(CODE_LOAD_FIELD_THIS):
		v6 = i
		i++
		libc.Xprintf(tls, __ccgo_ts+15534, libc.VaList(bp+8, __ccgo_ts+15644, libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(v6))))))
	case int32(CODE_STORE_FIELD_THIS):
		v7 = i
		i++
		libc.Xprintf(tls, __ccgo_ts+15534, libc.VaList(bp+8, __ccgo_ts+15660, libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(v7))))))
	case int32(CODE_LOAD_FIELD):
		v8 = i
		i++
		libc.Xprintf(tls, __ccgo_ts+15534, libc.VaList(bp+8, __ccgo_ts+15677, libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(v8))))))
	case int32(CODE_STORE_FIELD):
		v9 = i
		i++
		libc.Xprintf(tls, __ccgo_ts+15534, libc.VaList(bp+8, __ccgo_ts+15688, libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(v9))))))
	case int32(CODE_POP):
		libc.Xprintf(tls, __ccgo_ts+15700, 0)
	case int32(CODE_CALL_0):
		fallthrough
	case int32(CODE_CALL_1):
		fallthrough
	case int32(CODE_CALL_2):
		fallthrough
	case int32(CODE_CALL_3):
		fallthrough
	case int32(CODE_CALL_4):
		fallthrough
	case int32(CODE_CALL_5):
		fallthrough
	case int32(CODE_CALL_6):
		fallthrough
	case int32(CODE_CALL_7):
		fallthrough
	case int32(CODE_CALL_8):
		fallthrough
	case int32(CODE_CALL_9):
		fallthrough
	case int32(CODE_CALL_10):
		fallthrough
	case int32(CODE_CALL_11):
		fallthrough
	case int32(CODE_CALL_12):
		fallthrough
	case int32(CODE_CALL_13):
		fallthrough
	case int32(CODE_CALL_14):
		fallthrough
	case int32(CODE_CALL_15):
		fallthrough
	case int32(CODE_CALL_16):
		numArgs = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1))))) - int32(CODE_CALL_0)
		i += int32(2)
		symbol = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15705, libc.VaList(bp+8, numArgs, symbol, *(*uintptr)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FmethodNames.Fdata + uintptr(symbol)*8))+32))
	case int32(CODE_SUPER_0):
		fallthrough
	case int32(CODE_SUPER_1):
		fallthrough
	case int32(CODE_SUPER_2):
		fallthrough
	case int32(CODE_SUPER_3):
		fallthrough
	case int32(CODE_SUPER_4):
		fallthrough
	case int32(CODE_SUPER_5):
		fallthrough
	case int32(CODE_SUPER_6):
		fallthrough
	case int32(CODE_SUPER_7):
		fallthrough
	case int32(CODE_SUPER_8):
		fallthrough
	case int32(CODE_SUPER_9):
		fallthrough
	case int32(CODE_SUPER_10):
		fallthrough
	case int32(CODE_SUPER_11):
		fallthrough
	case int32(CODE_SUPER_12):
		fallthrough
	case int32(CODE_SUPER_13):
		fallthrough
	case int32(CODE_SUPER_14):
		fallthrough
	case int32(CODE_SUPER_15):
		fallthrough
	case int32(CODE_SUPER_16):
		numArgs1 = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1))))) - int32(CODE_SUPER_0)
		i += int32(2)
		symbol1 = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		i += int32(2)
		superclass = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15726, libc.VaList(bp+8, numArgs1, symbol1, *(*uintptr)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FmethodNames.Fdata + uintptr(symbol1)*8))+32, superclass))
	case int32(CODE_JUMP):
		i += int32(2)
		offset = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15752, libc.VaList(bp+8, __ccgo_ts+15769, offset, i+offset))
	case int32(CODE_LOOP):
		i += int32(2)
		offset1 = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15752, libc.VaList(bp+8, __ccgo_ts+15774, offset1, i-offset1))
	case int32(CODE_JUMP_IF):
		i += int32(2)
		offset2 = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15752, libc.VaList(bp+8, __ccgo_ts+15779, offset2, i+offset2))
	case int32(CODE_AND):
		i += int32(2)
		offset3 = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15752, libc.VaList(bp+8, __ccgo_ts+15787, offset3, i+offset3))
	case int32(CODE_OR):
		i += int32(2)
		offset4 = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15752, libc.VaList(bp+8, __ccgo_ts+15791, offset4, i+offset4))
	case int32(CODE_CLOSE_UPVALUE):
		libc.Xprintf(tls, __ccgo_ts+15794, 0)
	case int32(CODE_RETURN):
		libc.Xprintf(tls, __ccgo_ts+15809, 0)
	case int32(CODE_CLOSURE):
		i += int32(2)
		constant1 = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15817, libc.VaList(bp+8, __ccgo_ts+15828, constant1))
		XwrenDumpValue(tls, *(*Value)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fconstants.Fdata + uintptr(constant1)*8)))
		libc.Xprintf(tls, __ccgo_ts+15836, 0)
		loadedFn = uintptr(*(*Value)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fconstants.Fdata + uintptr(constant1)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
		j = 0
		for {
			if !(j < (*ObjFn)(unsafe.Pointer(loadedFn)).FnumUpvalues) {
				break
			}
			v11 = i
			i++
			isLocal = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(v11))))
			v12 = i
			i++
			index = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(v12))))
			if j > 0 {
				libc.Xprintf(tls, __ccgo_ts+15838, 0)
			}
			if isLocal != 0 {
				v13 = __ccgo_ts + 15841
			} else {
				v13 = __ccgo_ts + 15847
			}
			libc.Xprintf(tls, __ccgo_ts+15855, libc.VaList(bp+8, v13, index))
			goto _10
		_10:
			;
			j++
		}
		libc.Xprintf(tls, __ccgo_ts+15861, 0)
	case int32(CODE_CONSTRUCT):
		libc.Xprintf(tls, __ccgo_ts+15863, 0)
	case int32(CODE_FOREIGN_CONSTRUCT):
		libc.Xprintf(tls, __ccgo_ts+15874, 0)
	case int32(CODE_CLASS):
		v14 = i
		i++
		numFields = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(v14))))
		libc.Xprintf(tls, __ccgo_ts+15893, libc.VaList(bp+8, __ccgo_ts+15911, numFields))
	case int32(CODE_FOREIGN_CLASS):
		libc.Xprintf(tls, __ccgo_ts+15917, 0)
	case int32(CODE_END_CLASS):
		libc.Xprintf(tls, __ccgo_ts+15932, 0)
	case int32(CODE_METHOD_INSTANCE):
		i += int32(2)
		symbol2 = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15595, libc.VaList(bp+8, __ccgo_ts+15943, symbol2, *(*uintptr)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FmethodNames.Fdata + uintptr(symbol2)*8))+32))
	case int32(CODE_METHOD_STATIC):
		i += int32(2)
		symbol3 = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15595, libc.VaList(bp+8, __ccgo_ts+15959, symbol3, *(*uintptr)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FmethodNames.Fdata + uintptr(symbol3)*8))+32))
	case int32(CODE_END_MODULE):
		libc.Xprintf(tls, __ccgo_ts+15973, 0)
	case int32(CODE_IMPORT_MODULE):
		i += int32(2)
		name = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15365, libc.VaList(bp+8, __ccgo_ts+15985, name))
		XwrenDumpValue(tls, *(*Value)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fconstants.Fdata + uintptr(name)*8)))
		libc.Xprintf(tls, __ccgo_ts+15386, 0)
	case int32(CODE_IMPORT_VARIABLE):
		i += int32(2)
		variable = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))
		libc.Xprintf(tls, __ccgo_ts+15365, libc.VaList(bp+8, __ccgo_ts+15999, variable))
		XwrenDumpValue(tls, *(*Value)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fconstants.Fdata + uintptr(variable)*8)))
		libc.Xprintf(tls, __ccgo_ts+15386, 0)
	case int32(CODE_END):
		libc.Xprintf(tls, __ccgo_ts+16015, 0)
	default:
		libc.Xprintf(tls, __ccgo_ts+16020, libc.VaList(bp+8, libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytecode + uintptr(i-int32(1)))))))
		break
	}
	// Return how many bytes this instruction takes, or -1 if it's an END.
	if code == int32(CODE_END) {
		return -int32(1)
	}
	return i - start
}

func XwrenDumpInstruction(tls *libc.TLS, vm uintptr, fn uintptr, i int32) (r int32) {
	return dumpInstruction(tls, vm, fn, i, libc.UintptrFromInt32(0))
}

func XwrenDumpCode(tls *libc.TLS, vm uintptr, fn uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i, offset int32
	var v1 uintptr
	var _ /* lastLine at bp+0 */ int32
	_, _, _ = i, offset, v1
	if (*ObjModule)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fmodule)).Fname == libc.UintptrFromInt32(0) {
		v1 = __ccgo_ts + 16034
	} else {
		v1 = (*ObjModule)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fmodule)).Fname + 32
	}
	libc.Xprintf(tls, __ccgo_ts+16041, libc.VaList(bp+16, v1, (*FnDebug)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fdebug)).Fname))
	i = 0
	*(*int32)(unsafe.Pointer(bp)) = -int32(1)
	for {
		offset = dumpInstruction(tls, vm, fn, i, bp)
		if offset == -int32(1) {
			break
		}
		i += offset
		goto _2
	_2:
	}
	libc.Xprintf(tls, __ccgo_ts+15861, 0)
}

func XwrenDumpStack(tls *libc.TLS, fiber uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var slot uintptr
	_ = slot
	libc.Xprintf(tls, __ccgo_ts+16049, libc.VaList(bp+8, fiber))
	slot = (*ObjFiber)(unsafe.Pointer(fiber)).Fstack
	for {
		if !(slot < (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop) {
			break
		}
		XwrenDumpValue(tls, *(*Value)(unsafe.Pointer(slot)))
		libc.Xprintf(tls, __ccgo_ts+16061, 0)
		goto _1
	_1:
		;
		slot += 8
	}
	libc.Xprintf(tls, __ccgo_ts+15861, 0)
}

const UINT32_MAX3 = 4294967295

func __FLOAT_BITS3(tls *libc.TLS, __f float32) (r uint32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint32
		F__f float32
	}
	*(*float32)(unsafe.Pointer(bp)) = __f
	return *(*uint32)(unsafe.Pointer(bp))
}

func __DOUBLE_BITS3(tls *libc.TLS, __f float64) (r uint64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint64
		F__f float64
	}
	*(*float64)(unsafe.Pointer(bp)) = __f
	return *(*uint64)(unsafe.Pointer(bp))
}

func __islessf3(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS3(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS3(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __isless3(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS3(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS3(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessl3(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS3(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS3(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessequalf3(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS3(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS3(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequal3(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS3(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS3(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequall3(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS3(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS3(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessgreaterf3(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS3(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS3(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreater3(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS3(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS3(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreaterl3(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS3(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS3(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __isgreaterf3(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS3(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS3(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreater3(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS3(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS3(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterl3(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS3(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS3(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterequalf3(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS3(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS3(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequal3(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS3(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS3(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequall3(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS3(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS3(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func wrenDoubleFromBits3(tls *libc.TLS, bits uint64_t) (r float64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*uint64_t)(unsafe.Pointer(bp)) = bits
	return *(*float64)(unsafe.Pointer(bp))
}

func wrenDoubleToBits3(tls *libc.TLS, num float64) (r uint64_t) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*float64)(unsafe.Pointer(bp)) = num
	return *(*uint64_t)(unsafe.Pointer(bp))
}

func wrenAppendCallFrame3(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, stackStart uintptr) {
	var frame, v2 uintptr
	var v1 int32
	_, _, _ = frame, v1, v2
	v2 = fiber + 56
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2))++
	frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr(v1)*24
	(*CallFrame)(unsafe.Pointer(frame)).FstackStart = stackStart
	(*CallFrame)(unsafe.Pointer(frame)).Fclosure = closure
	(*CallFrame)(unsafe.Pointer(frame)).Fip = (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).Fcode.Fdata
}

func wrenHasError3(tls *libc.TLS, fiber uintptr) (r uint8) {
	return libc.BoolUint8(!((*ObjFiber)(unsafe.Pointer(fiber)).Ferror1 == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))))
}

func wrenStringEqualsCString3(tls *libc.TLS, a uintptr, b uintptr, length size_t) (r uint8) {
	return libc.BoolUint8(uint64((*ObjString)(unsafe.Pointer(a)).Flength) == length && libc.Xmemcmp(tls, a+32, b, length) == 0)
}

func wrenValuesSame3(tls *libc.TLS, a Value, b Value) (r uint8) {
	return libc.BoolUint8(a == b)
}

func wrenIsBool3(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)))
}

func wrenIsObjType3(tls *libc.TLS, value Value, type1 ObjType) (r uint8) {
	return libc.BoolUint8(value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) && (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Ftype1 == type1)
}

func wrenObjectToValue3(tls *libc.TLS, obj uintptr) (r Value) {
	return libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000) | uint64(obj)
}

func wrenValueToNum3(tls *libc.TLS, value Value) (r float64) {
	return wrenDoubleFromBits3(tls, value)
}

func wrenNumToValue3(tls *libc.TLS, num float64) (r Value) {
	return wrenDoubleToBits3(tls, num)
}

func wrenMapIsValidKey3(tls *libc.TLS, arg Value) (r uint8) {
	return libc.BoolUint8(wrenIsBool3(tls, arg) != 0 || wrenIsObjType3(tls, arg, int32(OBJ_CLASS)) != 0 || arg == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) || arg&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) || wrenIsObjType3(tls, arg, int32(OBJ_RANGE)) != 0 || wrenIsObjType3(tls, arg, int32(OBJ_STRING)) != 0)
}

func wrenCallFunction3(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, numArgs int32) {
	var max, needed, stackSize int32
	_, _, _ = max, needed, stackSize
	if (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames+int32(1) > (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity {
		max = (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity * int32(2)
		(*ObjFiber)(unsafe.Pointer(fiber)).Fframes = XwrenReallocate(tls, vm, (*ObjFiber)(unsafe.Pointer(fiber)).Fframes, uint64(24)*libc.Uint64FromInt32((*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity), uint64(24)*libc.Uint64FromInt32(max))
		(*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity = max
	}
	stackSize = int32((int64((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop) - int64((*ObjFiber)(unsafe.Pointer(fiber)).Fstack)) / 8)
	needed = stackSize + (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).FmaxSlots
	XwrenEnsureStack(tls, vm, fiber, needed)
	wrenAppendCallFrame3(tls, vm, fiber, closure, (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop-uintptr(numArgs)*8)
}

func wrenGetClassInline3(tls *libc.TLS, vm uintptr, value Value) (r uintptr) {
	if value&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	}
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		return (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).FclassObj
	}
	switch libc.Int32FromUint64(value & libc.Uint64FromInt32(libc.Int32FromInt32(MASK_TAG))) {
	case int32(TAG_FALSE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case TAG_NAN:
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	case int32(TAG_NULL):
		return (*WrenVM)(unsafe.Pointer(vm)).FnullClass
	case int32(TAG_TRUE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case int32(TAG_UNDEFINED):
		libc.X__builtin_unreachable(tls)
	}
	libc.X__builtin_unreachable(tls)
	return libc.UintptrFromInt32(0)
}

func wrenIsLocalName3(tls *libc.TLS, name uintptr) (r uint8) {
	return libc.BoolUint8(libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) >= int32('a') && libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) <= int32('z'))
}

func wrenIsFalsyValue3(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)))
}

// C documentation
//
//	// Validates that [value] is an integer within `[0, count)`. Also allows
//	// negative indices which map backwards from the end. Returns the valid positive
//	// index value. If invalid, reports an error and returns `UINT32_MAX`.
func validateIndexValue(tls *libc.TLS, vm uintptr, count uint32_t, value float64, argName uintptr) (r uint32_t) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	if !(XvalidateIntValue(tls, vm, value, argName) != 0) {
		return libc.Uint32FromUint32(0xffffffff)
	}
	// Negative indices count from the end.
	if value < libc.Float64FromInt32(0) {
		value = float64(count) + value
	}
	// Check bounds.
	if value >= libc.Float64FromInt32(0) && value < float64(count) {
		return uint32(value)
	}
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenStringFormat(tls, vm, __ccgo_ts+16065, libc.VaList(bp+8, argName))
	return libc.Uint32FromUint32(0xffffffff)
}

func XvalidateFn(tls *libc.TLS, vm uintptr, arg Value, argName uintptr) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	if wrenIsObjType3(tls, arg, int32(OBJ_CLOSURE)) != 0 {
		return uint8(true1)
	}
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenStringFormat(tls, vm, __ccgo_ts+16082, libc.VaList(bp+8, argName))
	return uint8(false1)
	return r
}

func XvalidateNum(tls *libc.TLS, vm uintptr, arg Value, argName uintptr) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	if arg&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
		return uint8(true1)
	}
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenStringFormat(tls, vm, __ccgo_ts+16104, libc.VaList(bp+8, argName))
	return uint8(false1)
	return r
}

func XvalidateIntValue(tls *libc.TLS, vm uintptr, value float64, argName uintptr) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	if libc.X__builtin_trunc(tls, value) == value {
		return uint8(true1)
	}
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenStringFormat(tls, vm, __ccgo_ts+16124, libc.VaList(bp+8, argName))
	return uint8(false1)
	return r
}

func XvalidateInt(tls *libc.TLS, vm uintptr, arg Value, argName uintptr) (r uint8) {
	// Make sure it's a number first.
	if !(XvalidateNum(tls, vm, arg, argName) != 0) {
		return uint8(false1)
	}
	return XvalidateIntValue(tls, vm, wrenValueToNum3(tls, arg), argName)
}

func XvalidateKey(tls *libc.TLS, vm uintptr, arg Value) (r uint8) {
	if wrenMapIsValidKey3(tls, arg) != 0 {
		return uint8(true1)
	}
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+16146, libc.Uint64FromInt64(26)-libc.Uint64FromInt32(1))
	return uint8(false1)
	return r
}

func XvalidateIndex(tls *libc.TLS, vm uintptr, arg Value, count uint32_t, argName uintptr) (r uint32_t) {
	if !(XvalidateNum(tls, vm, arg, argName) != 0) {
		return libc.Uint32FromUint32(0xffffffff)
	}
	return validateIndexValue(tls, vm, count, wrenValueToNum3(tls, arg), argName)
}

func XvalidateString(tls *libc.TLS, vm uintptr, arg Value, argName uintptr) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	if wrenIsObjType3(tls, arg, int32(OBJ_STRING)) != 0 {
		return uint8(true1)
	}
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenStringFormat(tls, vm, __ccgo_ts+16172, libc.VaList(bp+8, argName))
	return uint8(false1)
	return r
}

func XcalculateRange(tls *libc.TLS, vm uintptr, range1 uintptr, length uintptr, step uintptr) (r uint32_t) {
	var from, to uint32_t
	var value, v1 float64
	var v2 bool
	var v3, v4 int32
	_, _, _, _, _, _, _ = from, to, value, v1, v2, v3, v4
	*(*int32)(unsafe.Pointer(step)) = 0
	// Edge case: an empty range is allowed at the end of a sequence. This way,
	// list[0..-1] and list[0...list.count] can be used to copy a list even when
	// empty.
	if v2 = (*ObjRange)(unsafe.Pointer(range1)).Ffrom == float64(*(*uint32_t)(unsafe.Pointer(length))); v2 {
		if (*ObjRange)(unsafe.Pointer(range1)).FisInclusive != 0 {
			v1 = -libc.Float64FromFloat64(1)
		} else {
			v1 = float64(*(*uint32_t)(unsafe.Pointer(length)))
		}
	}
	if v2 && (*ObjRange)(unsafe.Pointer(range1)).Fto == v1 {
		*(*uint32_t)(unsafe.Pointer(length)) = uint32(0)
		return uint32(0)
	}
	from = validateIndexValue(tls, vm, *(*uint32_t)(unsafe.Pointer(length)), (*ObjRange)(unsafe.Pointer(range1)).Ffrom, __ccgo_ts+16192)
	if from == uint32(0xffffffff) {
		return libc.Uint32FromUint32(0xffffffff)
	}
	// Bounds check the end manually to handle exclusive ranges.
	value = (*ObjRange)(unsafe.Pointer(range1)).Fto
	if !(XvalidateIntValue(tls, vm, value, __ccgo_ts+16204) != 0) {
		return libc.Uint32FromUint32(0xffffffff)
	}
	// Negative indices count from the end.
	if value < libc.Float64FromInt32(0) {
		value = float64(*(*uint32_t)(unsafe.Pointer(length))) + value
	}
	// Convert the exclusive range to an inclusive one.
	if !((*ObjRange)(unsafe.Pointer(range1)).FisInclusive != 0) {
		// An exclusive range with the same start and end points is empty.
		if value == float64(from) {
			*(*uint32_t)(unsafe.Pointer(length)) = uint32(0)
			return from
		}
		// Shift the endpoint to make it inclusive, handling both increasing and
		// decreasing ranges.
		if value >= float64(from) {
			v3 = -int32(1)
		} else {
			v3 = int32(1)
		}
		value += float64(v3)
	}
	// Check bounds.
	if value < libc.Float64FromInt32(0) || value >= float64(*(*uint32_t)(unsafe.Pointer(length))) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+16214, libc.Uint64FromInt64(25)-libc.Uint64FromInt32(1))
		return libc.Uint32FromUint32(0xffffffff)
	}
	to = uint32(value)
	*(*uint32_t)(unsafe.Pointer(length)) = libc.Uint32FromInt32(libc.Xabs(tls, libc.Int32FromUint32(from-to)) + int32(1))
	if from < to {
		v4 = int32(1)
	} else {
		v4 = -int32(1)
	}
	*(*int32)(unsafe.Pointer(step)) = v4
	return from
}

func __FLOAT_BITS4(tls *libc.TLS, __f float32) (r uint32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint32
		F__f float32
	}
	*(*float32)(unsafe.Pointer(bp)) = __f
	return *(*uint32)(unsafe.Pointer(bp))
}

func __DOUBLE_BITS4(tls *libc.TLS, __f float64) (r uint64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint64
		F__f float64
	}
	*(*float64)(unsafe.Pointer(bp)) = __f
	return *(*uint64)(unsafe.Pointer(bp))
}

func __islessf4(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS4(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS4(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __isless4(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS4(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS4(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessl4(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS4(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS4(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessequalf4(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS4(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS4(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequal4(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS4(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS4(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequall4(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS4(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS4(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessgreaterf4(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS4(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS4(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreater4(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS4(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS4(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreaterl4(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS4(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS4(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __isgreaterf4(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS4(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS4(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreater4(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS4(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS4(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterl4(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS4(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS4(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterequalf4(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS4(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS4(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequal4(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS4(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS4(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequall4(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS4(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS4(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func wrenDoubleFromBits4(tls *libc.TLS, bits uint64_t) (r float64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*uint64_t)(unsafe.Pointer(bp)) = bits
	return *(*float64)(unsafe.Pointer(bp))
}

func wrenDoubleToBits4(tls *libc.TLS, num float64) (r uint64_t) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*float64)(unsafe.Pointer(bp)) = num
	return *(*uint64_t)(unsafe.Pointer(bp))
}

func wrenAppendCallFrame4(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, stackStart uintptr) {
	var frame, v2 uintptr
	var v1 int32
	_, _, _ = frame, v1, v2
	v2 = fiber + 56
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2))++
	frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr(v1)*24
	(*CallFrame)(unsafe.Pointer(frame)).FstackStart = stackStart
	(*CallFrame)(unsafe.Pointer(frame)).Fclosure = closure
	(*CallFrame)(unsafe.Pointer(frame)).Fip = (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).Fcode.Fdata
}

func wrenHasError4(tls *libc.TLS, fiber uintptr) (r uint8) {
	return libc.BoolUint8(!((*ObjFiber)(unsafe.Pointer(fiber)).Ferror1 == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))))
}

func wrenStringEqualsCString4(tls *libc.TLS, a uintptr, b uintptr, length size_t) (r uint8) {
	return libc.BoolUint8(uint64((*ObjString)(unsafe.Pointer(a)).Flength) == length && libc.Xmemcmp(tls, a+32, b, length) == 0)
}

func wrenValuesSame4(tls *libc.TLS, a Value, b Value) (r uint8) {
	return libc.BoolUint8(a == b)
}

func wrenIsBool4(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)))
}

func wrenIsObjType4(tls *libc.TLS, value Value, type1 ObjType) (r uint8) {
	return libc.BoolUint8(value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) && (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Ftype1 == type1)
}

func wrenObjectToValue4(tls *libc.TLS, obj uintptr) (r Value) {
	return libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000) | uint64(obj)
}

func wrenValueToNum4(tls *libc.TLS, value Value) (r float64) {
	return wrenDoubleFromBits4(tls, value)
}

func wrenNumToValue4(tls *libc.TLS, num float64) (r Value) {
	return wrenDoubleToBits4(tls, num)
}

func wrenMapIsValidKey4(tls *libc.TLS, arg Value) (r uint8) {
	return libc.BoolUint8(wrenIsBool4(tls, arg) != 0 || wrenIsObjType4(tls, arg, int32(OBJ_CLASS)) != 0 || arg == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) || arg&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) || wrenIsObjType4(tls, arg, int32(OBJ_RANGE)) != 0 || wrenIsObjType4(tls, arg, int32(OBJ_STRING)) != 0)
}

func wrenCallFunction4(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, numArgs int32) {
	var max, needed, stackSize int32
	_, _, _ = max, needed, stackSize
	if (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames+int32(1) > (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity {
		max = (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity * int32(2)
		(*ObjFiber)(unsafe.Pointer(fiber)).Fframes = XwrenReallocate(tls, vm, (*ObjFiber)(unsafe.Pointer(fiber)).Fframes, uint64(24)*libc.Uint64FromInt32((*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity), uint64(24)*libc.Uint64FromInt32(max))
		(*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity = max
	}
	stackSize = int32((int64((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop) - int64((*ObjFiber)(unsafe.Pointer(fiber)).Fstack)) / 8)
	needed = stackSize + (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).FmaxSlots
	XwrenEnsureStack(tls, vm, fiber, needed)
	wrenAppendCallFrame4(tls, vm, fiber, closure, (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop-uintptr(numArgs)*8)
}

func wrenGetClassInline4(tls *libc.TLS, vm uintptr, value Value) (r uintptr) {
	if value&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	}
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		return (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).FclassObj
	}
	switch libc.Int32FromUint64(value & libc.Uint64FromInt32(libc.Int32FromInt32(MASK_TAG))) {
	case int32(TAG_FALSE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case TAG_NAN:
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	case int32(TAG_NULL):
		return (*WrenVM)(unsafe.Pointer(vm)).FnullClass
	case int32(TAG_TRUE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case int32(TAG_UNDEFINED):
		libc.X__builtin_unreachable(tls)
	}
	libc.X__builtin_unreachable(tls)
	return libc.UintptrFromInt32(0)
}

func wrenIsLocalName4(tls *libc.TLS, name uintptr) (r uint8) {
	return libc.BoolUint8(libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) >= int32('a') && libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) <= int32('z'))
}

func wrenIsFalsyValue4(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)))
}

func XwrenByteBufferInit(tls *libc.TLS, buffer uintptr) {
	(*ByteBuffer)(unsafe.Pointer(buffer)).Fdata = libc.UintptrFromInt32(0)
	(*ByteBuffer)(unsafe.Pointer(buffer)).Fcapacity = 0
	(*ByteBuffer)(unsafe.Pointer(buffer)).Fcount = 0
}

func XwrenByteBufferClear(tls *libc.TLS, vm uintptr, buffer uintptr) {
	XwrenReallocate(tls, vm, (*ByteBuffer)(unsafe.Pointer(buffer)).Fdata, uint64(0), uint64(0))
	XwrenByteBufferInit(tls, buffer)
}

func XwrenByteBufferFill(tls *libc.TLS, vm uintptr, buffer uintptr, data uint8_t, count int32) {
	var capacity, i, v2 int32
	var v3 uintptr
	_, _, _, _ = capacity, i, v2, v3
	if (*ByteBuffer)(unsafe.Pointer(buffer)).Fcapacity < (*ByteBuffer)(unsafe.Pointer(buffer)).Fcount+count {
		capacity = XwrenPowerOf2Ceil(tls, (*ByteBuffer)(unsafe.Pointer(buffer)).Fcount+count)
		(*ByteBuffer)(unsafe.Pointer(buffer)).Fdata = XwrenReallocate(tls, vm, (*ByteBuffer)(unsafe.Pointer(buffer)).Fdata, libc.Uint64FromInt32((*ByteBuffer)(unsafe.Pointer(buffer)).Fcapacity)*uint64(1), libc.Uint64FromInt32(capacity)*uint64(1))
		(*ByteBuffer)(unsafe.Pointer(buffer)).Fcapacity = capacity
	}
	i = 0
	for {
		if !(i < count) {
			break
		}
		v3 = buffer + 8
		v2 = *(*int32)(unsafe.Pointer(v3))
		*(*int32)(unsafe.Pointer(v3))++
		*(*uint8_t)(unsafe.Pointer((*ByteBuffer)(unsafe.Pointer(buffer)).Fdata + uintptr(v2))) = data
		goto _1
	_1:
		;
		i++
	}
}

func XwrenByteBufferWrite(tls *libc.TLS, vm uintptr, buffer uintptr, data uint8_t) {
	XwrenByteBufferFill(tls, vm, buffer, data, int32(1))
}

func XwrenIntBufferInit(tls *libc.TLS, buffer uintptr) {
	(*IntBuffer)(unsafe.Pointer(buffer)).Fdata = libc.UintptrFromInt32(0)
	(*IntBuffer)(unsafe.Pointer(buffer)).Fcapacity = 0
	(*IntBuffer)(unsafe.Pointer(buffer)).Fcount = 0
}

func XwrenIntBufferClear(tls *libc.TLS, vm uintptr, buffer uintptr) {
	XwrenReallocate(tls, vm, (*IntBuffer)(unsafe.Pointer(buffer)).Fdata, uint64(0), uint64(0))
	XwrenIntBufferInit(tls, buffer)
}

func XwrenIntBufferFill(tls *libc.TLS, vm uintptr, buffer uintptr, data int32, count int32) {
	var capacity, i, v2 int32
	var v3 uintptr
	_, _, _, _ = capacity, i, v2, v3
	if (*IntBuffer)(unsafe.Pointer(buffer)).Fcapacity < (*IntBuffer)(unsafe.Pointer(buffer)).Fcount+count {
		capacity = XwrenPowerOf2Ceil(tls, (*IntBuffer)(unsafe.Pointer(buffer)).Fcount+count)
		(*IntBuffer)(unsafe.Pointer(buffer)).Fdata = XwrenReallocate(tls, vm, (*IntBuffer)(unsafe.Pointer(buffer)).Fdata, libc.Uint64FromInt32((*IntBuffer)(unsafe.Pointer(buffer)).Fcapacity)*uint64(4), libc.Uint64FromInt32(capacity)*uint64(4))
		(*IntBuffer)(unsafe.Pointer(buffer)).Fcapacity = capacity
	}
	i = 0
	for {
		if !(i < count) {
			break
		}
		v3 = buffer + 8
		v2 = *(*int32)(unsafe.Pointer(v3))
		*(*int32)(unsafe.Pointer(v3))++
		*(*int32)(unsafe.Pointer((*IntBuffer)(unsafe.Pointer(buffer)).Fdata + uintptr(v2)*4)) = data
		goto _1
	_1:
		;
		i++
	}
}

func XwrenIntBufferWrite(tls *libc.TLS, vm uintptr, buffer uintptr, data int32) {
	XwrenIntBufferFill(tls, vm, buffer, data, int32(1))
}

func XwrenStringBufferInit(tls *libc.TLS, buffer uintptr) {
	(*StringBuffer)(unsafe.Pointer(buffer)).Fdata = libc.UintptrFromInt32(0)
	(*StringBuffer)(unsafe.Pointer(buffer)).Fcapacity = 0
	(*StringBuffer)(unsafe.Pointer(buffer)).Fcount = 0
}

func XwrenStringBufferClear(tls *libc.TLS, vm uintptr, buffer uintptr) {
	XwrenReallocate(tls, vm, (*StringBuffer)(unsafe.Pointer(buffer)).Fdata, uint64(0), uint64(0))
	XwrenStringBufferInit(tls, buffer)
}

func XwrenStringBufferFill(tls *libc.TLS, vm uintptr, buffer uintptr, data uintptr, count int32) {
	var capacity, i, v2 int32
	var v3 uintptr
	_, _, _, _ = capacity, i, v2, v3
	if (*StringBuffer)(unsafe.Pointer(buffer)).Fcapacity < (*StringBuffer)(unsafe.Pointer(buffer)).Fcount+count {
		capacity = XwrenPowerOf2Ceil(tls, (*StringBuffer)(unsafe.Pointer(buffer)).Fcount+count)
		(*StringBuffer)(unsafe.Pointer(buffer)).Fdata = XwrenReallocate(tls, vm, (*StringBuffer)(unsafe.Pointer(buffer)).Fdata, libc.Uint64FromInt32((*StringBuffer)(unsafe.Pointer(buffer)).Fcapacity)*uint64(8), libc.Uint64FromInt32(capacity)*uint64(8))
		(*StringBuffer)(unsafe.Pointer(buffer)).Fcapacity = capacity
	}
	i = 0
	for {
		if !(i < count) {
			break
		}
		v3 = buffer + 8
		v2 = *(*int32)(unsafe.Pointer(v3))
		*(*int32)(unsafe.Pointer(v3))++
		*(*uintptr)(unsafe.Pointer((*StringBuffer)(unsafe.Pointer(buffer)).Fdata + uintptr(v2)*8)) = data
		goto _1
	_1:
		;
		i++
	}
}

func XwrenStringBufferWrite(tls *libc.TLS, vm uintptr, buffer uintptr, data uintptr) {
	XwrenStringBufferFill(tls, vm, buffer, data, int32(1))
}

func XwrenSymbolTableInit(tls *libc.TLS, symbols uintptr) {
	XwrenStringBufferInit(tls, symbols)
}

func XwrenSymbolTableClear(tls *libc.TLS, vm uintptr, symbols uintptr) {
	XwrenStringBufferClear(tls, vm, symbols)
}

func XwrenSymbolTableAdd(tls *libc.TLS, vm uintptr, symbols uintptr, name uintptr, length size_t) (r int32) {
	var symbol uintptr
	_ = symbol
	symbol = uintptr(XwrenNewStringLength(tls, vm, name, length) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	XwrenPushRoot(tls, vm, symbol)
	XwrenStringBufferWrite(tls, vm, symbols, symbol)
	XwrenPopRoot(tls, vm)
	return (*SymbolTable)(unsafe.Pointer(symbols)).Fcount - int32(1)
}

func XwrenSymbolTableEnsure(tls *libc.TLS, vm uintptr, symbols uintptr, name uintptr, length size_t) (r int32) {
	var existing int32
	_ = existing
	// See if the symbol is already defined.
	existing = XwrenSymbolTableFind(tls, symbols, name, length)
	if existing != -int32(1) {
		return existing
	}
	// New symbol, so add it.
	return XwrenSymbolTableAdd(tls, vm, symbols, name, length)
}

func XwrenSymbolTableFind(tls *libc.TLS, symbols uintptr, name uintptr, length size_t) (r int32) {
	var i int32
	_ = i
	// See if the symbol is already defined.
	// TODO: O(n). Do something better.
	i = 0
	for {
		if !(i < (*SymbolTable)(unsafe.Pointer(symbols)).Fcount) {
			break
		}
		if wrenStringEqualsCString4(tls, *(*uintptr)(unsafe.Pointer((*SymbolTable)(unsafe.Pointer(symbols)).Fdata + uintptr(i)*8)), name, length) != 0 {
			return i
		}
		goto _1
	_1:
		;
		i++
	}
	return -int32(1)
}

func XwrenBlackenSymbolTable(tls *libc.TLS, vm uintptr, symbolTable uintptr) {
	var i int32
	_ = i
	i = 0
	for {
		if !(i < (*SymbolTable)(unsafe.Pointer(symbolTable)).Fcount) {
			break
		}
		XwrenGrayObj(tls, vm, *(*uintptr)(unsafe.Pointer((*SymbolTable)(unsafe.Pointer(symbolTable)).Fdata + uintptr(i)*8)))
		goto _1
	_1:
		;
		i++
	}
	// Keep track of how much memory is still in use.
	*(*size_t)(unsafe.Pointer(vm + 112)) += libc.Uint64FromInt32((*SymbolTable)(unsafe.Pointer(symbolTable)).Fcapacity) * uint64(8)
}

func XwrenUtf8EncodeNumBytes(tls *libc.TLS, value int32) (r int32) {
	if value <= int32(0x7f) {
		return int32(1)
	}
	if value <= int32(0x7ff) {
		return int32(2)
	}
	if value <= int32(0xffff) {
		return int32(3)
	}
	if value <= int32(0x10ffff) {
		return int32(4)
	}
	return 0
}

func XwrenUtf8Encode(tls *libc.TLS, value int32, bytes uintptr) (r int32) {
	if value <= int32(0x7f) {
		// Single byte (i.e. fits in ASCII).
		*(*uint8_t)(unsafe.Pointer(bytes)) = libc.Uint8FromInt32(value & int32(0x7f))
		return int32(1)
	} else {
		if value <= int32(0x7ff) {
			// Two byte sequence: 110xxxxx 10xxxxxx.
			*(*uint8_t)(unsafe.Pointer(bytes)) = libc.Uint8FromInt32(int32(0xc0) | value&int32(0x7c0)>>int32(6))
			bytes++
			*(*uint8_t)(unsafe.Pointer(bytes)) = libc.Uint8FromInt32(int32(0x80) | value&int32(0x3f))
			return int32(2)
		} else {
			if value <= int32(0xffff) {
				// Three byte sequence: 1110xxxx 10xxxxxx 10xxxxxx.
				*(*uint8_t)(unsafe.Pointer(bytes)) = libc.Uint8FromInt32(int32(0xe0) | value&int32(0xf000)>>int32(12))
				bytes++
				*(*uint8_t)(unsafe.Pointer(bytes)) = libc.Uint8FromInt32(int32(0x80) | value&int32(0xfc0)>>int32(6))
				bytes++
				*(*uint8_t)(unsafe.Pointer(bytes)) = libc.Uint8FromInt32(int32(0x80) | value&int32(0x3f))
				return int32(3)
			} else {
				if value <= int32(0x10ffff) {
					// Four byte sequence: 11110xxx 10xxxxxx 10xxxxxx 10xxxxxx.
					*(*uint8_t)(unsafe.Pointer(bytes)) = libc.Uint8FromInt32(int32(0xf0) | value&int32(0x1c0000)>>int32(18))
					bytes++
					*(*uint8_t)(unsafe.Pointer(bytes)) = libc.Uint8FromInt32(int32(0x80) | value&int32(0x3f000)>>int32(12))
					bytes++
					*(*uint8_t)(unsafe.Pointer(bytes)) = libc.Uint8FromInt32(int32(0x80) | value&int32(0xfc0)>>int32(6))
					bytes++
					*(*uint8_t)(unsafe.Pointer(bytes)) = libc.Uint8FromInt32(int32(0x80) | value&int32(0x3f))
					return int32(4)
				}
			}
		}
	}
	// Invalid Unicode value. See: http://tools.ietf.org/html/rfc3629
	libc.X__builtin_unreachable(tls)
	return 0
}

func XwrenUtf8Decode(tls *libc.TLS, bytes uintptr, length uint32_t) (r int32) {
	var remainingBytes uint32_t
	var value int32
	_, _ = remainingBytes, value
	// Single byte (i.e. fits in ASCII).
	if libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytes))) <= int32(0x7f) {
		return libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytes)))
	}
	if libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytes)))&int32(0xe0) == int32(0xc0) {
		// Two byte sequence: 110xxxxx 10xxxxxx.
		value = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytes))) & int32(0x1f)
		remainingBytes = uint32(1)
	} else {
		if libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytes)))&int32(0xf0) == int32(0xe0) {
			// Three byte sequence: 1110xxxx	 10xxxxxx 10xxxxxx.
			value = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytes))) & int32(0x0f)
			remainingBytes = uint32(2)
		} else {
			if libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytes)))&int32(0xf8) == int32(0xf0) {
				// Four byte sequence: 11110xxx 10xxxxxx 10xxxxxx 10xxxxxx.
				value = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytes))) & int32(0x07)
				remainingBytes = uint32(3)
			} else {
				// Invalid UTF-8 sequence.
				return -int32(1)
			}
		}
	}
	// Don't read past the end of the buffer on truncated UTF-8.
	if remainingBytes > length-uint32(1) {
		return -int32(1)
	}
	for remainingBytes > uint32(0) {
		bytes++
		remainingBytes--
		// Remaining bytes must be of form 10xxxxxx.
		if libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytes)))&int32(0xc0) != int32(0x80) {
			return -int32(1)
		}
		value = value<<int32(6) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(bytes)))&int32(0x3f)
	}
	return value
}

func XwrenUtf8DecodeNumBytes(tls *libc.TLS, byte1 uint8_t) (r int32) {
	// If the byte starts with 10xxxxx, it's the middle of a UTF-8 sequence, so
	// don't count it at all.
	if libc.Int32FromUint8(byte1)&int32(0xc0) == int32(0x80) {
		return 0
	}
	// The first byte's high bits tell us how many bytes are in the UTF-8
	// sequence.
	if libc.Int32FromUint8(byte1)&int32(0xf8) == int32(0xf0) {
		return int32(4)
	}
	if libc.Int32FromUint8(byte1)&int32(0xf0) == int32(0xe0) {
		return int32(3)
	}
	if libc.Int32FromUint8(byte1)&int32(0xe0) == int32(0xc0) {
		return int32(2)
	}
	return int32(1)
}

// C documentation
//
//	// From: http://graphics.stanford.edu/~seander/bithacks.html#RoundUpPowerOf2Float
func XwrenPowerOf2Ceil(tls *libc.TLS, n int32) (r int32) {
	n--
	n |= n >> int32(1)
	n |= n >> int32(2)
	n |= n >> int32(4)
	n |= n >> int32(8)
	n |= n >> int32(16)
	n++
	return n
}

func XwrenValidateIndex(tls *libc.TLS, count uint32_t, value int64_t) (r uint32_t) {
	// Negative indices count from the end.
	if value < 0 {
		value = libc.Int64FromUint32(count) + value
	}
	// Check bounds.
	if value >= 0 && value < libc.Int64FromUint32(count) {
		return libc.Uint32FromInt64(value)
	}
	return libc.Uint32FromUint32(0xffffffff)
}

const GROW_FACTOR = 2
const INITIAL_CALL_FRAMES = 4
const MAP_LOAD_PERCENT = 75
const MIN_CAPACITY = 16
const UINT8_MAX1 = 255

func __FLOAT_BITS5(tls *libc.TLS, __f float32) (r uint32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint32
		F__f float32
	}
	*(*float32)(unsafe.Pointer(bp)) = __f
	return *(*uint32)(unsafe.Pointer(bp))
}

func __DOUBLE_BITS5(tls *libc.TLS, __f float64) (r uint64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint64
		F__f float64
	}
	*(*float64)(unsafe.Pointer(bp)) = __f
	return *(*uint64)(unsafe.Pointer(bp))
}

func __islessf5(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS5(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS5(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __isless5(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS5(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS5(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessl5(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS5(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS5(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessequalf5(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS5(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS5(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequal5(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS5(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS5(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequall5(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS5(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS5(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessgreaterf5(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS5(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS5(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreater5(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS5(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS5(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreaterl5(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS5(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS5(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __isgreaterf5(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS5(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS5(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreater5(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS5(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS5(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterl5(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS5(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS5(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterequalf5(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS5(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS5(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequal5(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS5(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS5(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequall5(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS5(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS5(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func wrenDoubleFromBits5(tls *libc.TLS, bits uint64_t) (r float64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*uint64_t)(unsafe.Pointer(bp)) = bits
	return *(*float64)(unsafe.Pointer(bp))
}

func wrenDoubleToBits5(tls *libc.TLS, num float64) (r uint64_t) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*float64)(unsafe.Pointer(bp)) = num
	return *(*uint64_t)(unsafe.Pointer(bp))
}

func wrenAppendCallFrame5(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, stackStart uintptr) {
	var frame, v2 uintptr
	var v1 int32
	_, _, _ = frame, v1, v2
	v2 = fiber + 56
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2))++
	frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr(v1)*24
	(*CallFrame)(unsafe.Pointer(frame)).FstackStart = stackStart
	(*CallFrame)(unsafe.Pointer(frame)).Fclosure = closure
	(*CallFrame)(unsafe.Pointer(frame)).Fip = (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).Fcode.Fdata
}

func wrenHasError5(tls *libc.TLS, fiber uintptr) (r uint8) {
	return libc.BoolUint8(!((*ObjFiber)(unsafe.Pointer(fiber)).Ferror1 == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))))
}

func wrenStringEqualsCString5(tls *libc.TLS, a uintptr, b uintptr, length size_t) (r uint8) {
	return libc.BoolUint8(uint64((*ObjString)(unsafe.Pointer(a)).Flength) == length && libc.Xmemcmp(tls, a+32, b, length) == 0)
}

func wrenValuesSame5(tls *libc.TLS, a Value, b Value) (r uint8) {
	return libc.BoolUint8(a == b)
}

func wrenIsBool5(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)))
}

func wrenIsObjType5(tls *libc.TLS, value Value, type1 ObjType) (r uint8) {
	return libc.BoolUint8(value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) && (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Ftype1 == type1)
}

func wrenObjectToValue5(tls *libc.TLS, obj uintptr) (r Value) {
	return libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000) | uint64(obj)
}

func wrenValueToNum5(tls *libc.TLS, value Value) (r float64) {
	return wrenDoubleFromBits5(tls, value)
}

func wrenNumToValue5(tls *libc.TLS, num float64) (r Value) {
	return wrenDoubleToBits5(tls, num)
}

func wrenMapIsValidKey5(tls *libc.TLS, arg Value) (r uint8) {
	return libc.BoolUint8(wrenIsBool5(tls, arg) != 0 || wrenIsObjType5(tls, arg, int32(OBJ_CLASS)) != 0 || arg == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) || arg&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) || wrenIsObjType5(tls, arg, int32(OBJ_RANGE)) != 0 || wrenIsObjType5(tls, arg, int32(OBJ_STRING)) != 0)
}

func wrenCallFunction5(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, numArgs int32) {
	var max, needed, stackSize int32
	_, _, _ = max, needed, stackSize
	if (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames+int32(1) > (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity {
		max = (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity * int32(2)
		(*ObjFiber)(unsafe.Pointer(fiber)).Fframes = XwrenReallocate(tls, vm, (*ObjFiber)(unsafe.Pointer(fiber)).Fframes, uint64(24)*libc.Uint64FromInt32((*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity), uint64(24)*libc.Uint64FromInt32(max))
		(*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity = max
	}
	stackSize = int32((int64((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop) - int64((*ObjFiber)(unsafe.Pointer(fiber)).Fstack)) / 8)
	needed = stackSize + (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).FmaxSlots
	XwrenEnsureStack(tls, vm, fiber, needed)
	wrenAppendCallFrame5(tls, vm, fiber, closure, (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop-uintptr(numArgs)*8)
}

func wrenGetClassInline5(tls *libc.TLS, vm uintptr, value Value) (r uintptr) {
	if value&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	}
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		return (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).FclassObj
	}
	switch libc.Int32FromUint64(value & libc.Uint64FromInt32(libc.Int32FromInt32(MASK_TAG))) {
	case int32(TAG_FALSE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case TAG_NAN:
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	case int32(TAG_NULL):
		return (*WrenVM)(unsafe.Pointer(vm)).FnullClass
	case int32(TAG_TRUE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case int32(TAG_UNDEFINED):
		libc.X__builtin_unreachable(tls)
	}
	libc.X__builtin_unreachable(tls)
	return libc.UintptrFromInt32(0)
}

func wrenIsLocalName5(tls *libc.TLS, name uintptr) (r uint8) {
	return libc.BoolUint8(libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) >= int32('a') && libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) <= int32('z'))
}

func wrenIsFalsyValue5(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)))
}

// TODO: Tune these.
// The initial (and minimum) capacity of a non-empty list or map object.

// The rate at which a collection's capacity grows when the size exceeds the
// current capacity. The new capacity will be determined by *multiplying* the
// old capacity by this. Growing geometrically is necessary to ensure that
// adding to a collection has O(1) amortized complexity.

// The maximum percentage of map entries that can be filled before the map is
// grown. A lower load takes more memory but reduces collisions which makes
// lookup faster.

// The number of call frames initially allocated when a fiber is created. Making
// this smaller makes fibers use less memory (at first) but spends more time
// reallocating when the call stack grows.
func XwrenValueBufferInit(tls *libc.TLS, buffer uintptr) {
	(*ValueBuffer)(unsafe.Pointer(buffer)).Fdata = libc.UintptrFromInt32(0)
	(*ValueBuffer)(unsafe.Pointer(buffer)).Fcapacity = 0
	(*ValueBuffer)(unsafe.Pointer(buffer)).Fcount = 0
}

func XwrenValueBufferClear(tls *libc.TLS, vm uintptr, buffer uintptr) {
	XwrenReallocate(tls, vm, (*ValueBuffer)(unsafe.Pointer(buffer)).Fdata, uint64(0), uint64(0))
	XwrenValueBufferInit(tls, buffer)
}

func XwrenValueBufferFill(tls *libc.TLS, vm uintptr, buffer uintptr, data Value, count int32) {
	var capacity, i, v2 int32
	var v3 uintptr
	_, _, _, _ = capacity, i, v2, v3
	if (*ValueBuffer)(unsafe.Pointer(buffer)).Fcapacity < (*ValueBuffer)(unsafe.Pointer(buffer)).Fcount+count {
		capacity = XwrenPowerOf2Ceil(tls, (*ValueBuffer)(unsafe.Pointer(buffer)).Fcount+count)
		(*ValueBuffer)(unsafe.Pointer(buffer)).Fdata = XwrenReallocate(tls, vm, (*ValueBuffer)(unsafe.Pointer(buffer)).Fdata, libc.Uint64FromInt32((*ValueBuffer)(unsafe.Pointer(buffer)).Fcapacity)*uint64(8), libc.Uint64FromInt32(capacity)*uint64(8))
		(*ValueBuffer)(unsafe.Pointer(buffer)).Fcapacity = capacity
	}
	i = 0
	for {
		if !(i < count) {
			break
		}
		v3 = buffer + 8
		v2 = *(*int32)(unsafe.Pointer(v3))
		*(*int32)(unsafe.Pointer(v3))++
		*(*Value)(unsafe.Pointer((*ValueBuffer)(unsafe.Pointer(buffer)).Fdata + uintptr(v2)*8)) = data
		goto _1
	_1:
		;
		i++
	}
}

func XwrenValueBufferWrite(tls *libc.TLS, vm uintptr, buffer uintptr, data Value) {
	XwrenValueBufferFill(tls, vm, buffer, data, int32(1))
}

func XwrenMethodBufferInit(tls *libc.TLS, buffer uintptr) {
	(*MethodBuffer)(unsafe.Pointer(buffer)).Fdata = libc.UintptrFromInt32(0)
	(*MethodBuffer)(unsafe.Pointer(buffer)).Fcapacity = 0
	(*MethodBuffer)(unsafe.Pointer(buffer)).Fcount = 0
}

func XwrenMethodBufferClear(tls *libc.TLS, vm uintptr, buffer uintptr) {
	XwrenReallocate(tls, vm, (*MethodBuffer)(unsafe.Pointer(buffer)).Fdata, uint64(0), uint64(0))
	XwrenMethodBufferInit(tls, buffer)
}

func XwrenMethodBufferFill(tls *libc.TLS, vm uintptr, buffer uintptr, data Method, count int32) {
	var capacity, i, v2 int32
	var v3 uintptr
	_, _, _, _ = capacity, i, v2, v3
	if (*MethodBuffer)(unsafe.Pointer(buffer)).Fcapacity < (*MethodBuffer)(unsafe.Pointer(buffer)).Fcount+count {
		capacity = XwrenPowerOf2Ceil(tls, (*MethodBuffer)(unsafe.Pointer(buffer)).Fcount+count)
		(*MethodBuffer)(unsafe.Pointer(buffer)).Fdata = XwrenReallocate(tls, vm, (*MethodBuffer)(unsafe.Pointer(buffer)).Fdata, libc.Uint64FromInt32((*MethodBuffer)(unsafe.Pointer(buffer)).Fcapacity)*uint64(16), libc.Uint64FromInt32(capacity)*uint64(16))
		(*MethodBuffer)(unsafe.Pointer(buffer)).Fcapacity = capacity
	}
	i = 0
	for {
		if !(i < count) {
			break
		}
		v3 = buffer + 8
		v2 = *(*int32)(unsafe.Pointer(v3))
		*(*int32)(unsafe.Pointer(v3))++
		*(*Method)(unsafe.Pointer((*MethodBuffer)(unsafe.Pointer(buffer)).Fdata + uintptr(v2)*16)) = data
		goto _1
	_1:
		;
		i++
	}
}

func XwrenMethodBufferWrite(tls *libc.TLS, vm uintptr, buffer uintptr, data Method) {
	XwrenMethodBufferFill(tls, vm, buffer, data, int32(1))
}

func initObj(tls *libc.TLS, vm uintptr, obj uintptr, type1 ObjType, classObj uintptr) {
	(*Obj)(unsafe.Pointer(obj)).Ftype1 = type1
	(*Obj)(unsafe.Pointer(obj)).FisDark = uint8(false1)
	(*Obj)(unsafe.Pointer(obj)).FclassObj = classObj
	(*Obj)(unsafe.Pointer(obj)).Fnext = (*WrenVM)(unsafe.Pointer(vm)).Ffirst
	(*WrenVM)(unsafe.Pointer(vm)).Ffirst = obj
}

func XwrenNewSingleClass(tls *libc.TLS, vm uintptr, numFields int32, name uintptr) (r uintptr) {
	var classObj uintptr
	_ = classObj
	classObj = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(72))
	initObj(tls, vm, classObj, int32(OBJ_CLASS), libc.UintptrFromInt32(0))
	(*ObjClass)(unsafe.Pointer(classObj)).Fsuperclass = libc.UintptrFromInt32(0)
	(*ObjClass)(unsafe.Pointer(classObj)).FnumFields = numFields
	(*ObjClass)(unsafe.Pointer(classObj)).Fname = name
	(*ObjClass)(unsafe.Pointer(classObj)).Fattributes = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	XwrenPushRoot(tls, vm, classObj)
	XwrenMethodBufferInit(tls, classObj+40)
	XwrenPopRoot(tls, vm)
	return classObj
}

func XwrenBindSuperclass(tls *libc.TLS, vm uintptr, subclass uintptr, superclass uintptr) {
	var i int32
	_ = i
	(*ObjClass)(unsafe.Pointer(subclass)).Fsuperclass = superclass
	// Include the superclass in the total number of fields.
	if (*ObjClass)(unsafe.Pointer(subclass)).FnumFields != -int32(1) {
		*(*int32)(unsafe.Pointer(subclass + 32)) += (*ObjClass)(unsafe.Pointer(superclass)).FnumFields
	} else {
	}
	// Inherit methods from its superclass.
	i = 0
	for {
		if !(i < (*ObjClass)(unsafe.Pointer(superclass)).Fmethods.Fcount) {
			break
		}
		XwrenBindMethod(tls, vm, subclass, i, *(*Method)(unsafe.Pointer((*ObjClass)(unsafe.Pointer(superclass)).Fmethods.Fdata + uintptr(i)*16)))
		goto _1
	_1:
		;
		i++
	}
}

func XwrenNewClass(tls *libc.TLS, vm uintptr, superclass uintptr, numFields int32, name uintptr) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var classObj, metaclass uintptr
	var metaclassName Value
	_, _, _ = classObj, metaclass, metaclassName
	// Create the metaclass.
	metaclassName = XwrenStringFormat(tls, vm, __ccgo_ts+16239, libc.VaList(bp+8, wrenObjectToValue5(tls, name)))
	XwrenPushRoot(tls, vm, uintptr(metaclassName & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	metaclass = XwrenNewSingleClass(tls, vm, 0, uintptr(metaclassName & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	(*ObjClass)(unsafe.Pointer(metaclass)).Fobj.FclassObj = (*WrenVM)(unsafe.Pointer(vm)).FclassClass
	XwrenPopRoot(tls, vm)
	// Make sure the metaclass isn't collected when we allocate the class.
	XwrenPushRoot(tls, vm, metaclass)
	// Metaclasses always inherit Class and do not parallel the non-metaclass
	// hierarchy.
	XwrenBindSuperclass(tls, vm, metaclass, (*WrenVM)(unsafe.Pointer(vm)).FclassClass)
	classObj = XwrenNewSingleClass(tls, vm, numFields, name)
	// Make sure the class isn't collected while the inherited methods are being
	// bound.
	XwrenPushRoot(tls, vm, classObj)
	(*ObjClass)(unsafe.Pointer(classObj)).Fobj.FclassObj = metaclass
	XwrenBindSuperclass(tls, vm, classObj, superclass)
	XwrenPopRoot(tls, vm)
	XwrenPopRoot(tls, vm)
	return classObj
}

func XwrenBindMethod(tls *libc.TLS, vm uintptr, classObj uintptr, symbol int32, method Method) {
	var noMethod Method
	_ = noMethod
	// Make sure the buffer is big enough to contain the symbol's index.
	if symbol >= (*ObjClass)(unsafe.Pointer(classObj)).Fmethods.Fcount {
		noMethod.Ftype1 = int32(METHOD_NONE)
		XwrenMethodBufferFill(tls, vm, classObj+40, noMethod, symbol-(*ObjClass)(unsafe.Pointer(classObj)).Fmethods.Fcount+int32(1))
	}
	*(*Method)(unsafe.Pointer((*ObjClass)(unsafe.Pointer(classObj)).Fmethods.Fdata + uintptr(symbol)*16)) = method
}

func XwrenNewClosure(tls *libc.TLS, vm uintptr, fn uintptr) (r uintptr) {
	var closure uintptr
	var i int32
	_, _ = closure, i
	closure = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(32)+uint64(8)*libc.Uint64FromInt32((*ObjFn)(unsafe.Pointer(fn)).FnumUpvalues))
	initObj(tls, vm, closure, int32(OBJ_CLOSURE), (*WrenVM)(unsafe.Pointer(vm)).FfnClass)
	(*ObjClosure)(unsafe.Pointer(closure)).Ffn = fn
	// Clear the upvalue array. We need to do this in case a GC is triggered
	// after the closure is created but before the upvalue array is populated.
	i = 0
	for {
		if !(i < (*ObjFn)(unsafe.Pointer(fn)).FnumUpvalues) {
			break
		}
		*(*uintptr)(unsafe.Pointer(closure + 32 + uintptr(i)*8)) = libc.UintptrFromInt32(0)
		goto _1
	_1:
		;
		i++
	}
	return closure
}

func XwrenNewFiber(tls *libc.TLS, vm uintptr, closure uintptr) (r uintptr) {
	var fiber, frames, stack uintptr
	var stackCapacity, v1 int32
	_, _, _, _, _ = fiber, frames, stack, stackCapacity, v1
	// Allocate the arrays before the fiber in case it triggers a GC.
	frames = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), libc.Uint64FromInt64(24)*libc.Uint64FromInt32(libc.Int32FromInt32(INITIAL_CALL_FRAMES)))
	if closure == libc.UintptrFromInt32(0) {
		v1 = int32(1)
	} else {
		v1 = XwrenPowerOf2Ceil(tls, (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).FmaxSlots+int32(1))
	}
	// Add one slot for the unused implicit receiver slot that the compiler
	// assumes all functions have.
	stackCapacity = v1
	stack = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(8)*libc.Uint64FromInt32(stackCapacity))
	fiber = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(96))
	initObj(tls, vm, fiber, int32(OBJ_FIBER), (*WrenVM)(unsafe.Pointer(vm)).FfiberClass)
	(*ObjFiber)(unsafe.Pointer(fiber)).Fstack = stack
	(*ObjFiber)(unsafe.Pointer(fiber)).FstackTop = (*ObjFiber)(unsafe.Pointer(fiber)).Fstack
	(*ObjFiber)(unsafe.Pointer(fiber)).FstackCapacity = stackCapacity
	(*ObjFiber)(unsafe.Pointer(fiber)).Fframes = frames
	(*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity = int32(INITIAL_CALL_FRAMES)
	(*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames = 0
	(*ObjFiber)(unsafe.Pointer(fiber)).FopenUpvalues = libc.UintptrFromInt32(0)
	(*ObjFiber)(unsafe.Pointer(fiber)).Fcaller = libc.UintptrFromInt32(0)
	(*ObjFiber)(unsafe.Pointer(fiber)).Ferror1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	(*ObjFiber)(unsafe.Pointer(fiber)).Fstate = int32(FIBER_OTHER)
	if closure != libc.UintptrFromInt32(0) {
		// Initialize the first call frame.
		wrenAppendCallFrame5(tls, vm, fiber, closure, (*ObjFiber)(unsafe.Pointer(fiber)).Fstack)
		// The first slot always holds the closure.
		*(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop)) = wrenObjectToValue5(tls, closure)
		(*ObjFiber)(unsafe.Pointer(fiber)).FstackTop += 8
	}
	return fiber
}

func XwrenEnsureStack(tls *libc.TLS, vm uintptr, fiber uintptr, needed int32) {
	var capacity, i int32
	var frame, oldStack, upvalue uintptr
	_, _, _, _, _ = capacity, frame, i, oldStack, upvalue
	if (*ObjFiber)(unsafe.Pointer(fiber)).FstackCapacity >= needed {
		return
	}
	capacity = XwrenPowerOf2Ceil(tls, needed)
	oldStack = (*ObjFiber)(unsafe.Pointer(fiber)).Fstack
	(*ObjFiber)(unsafe.Pointer(fiber)).Fstack = XwrenReallocate(tls, vm, (*ObjFiber)(unsafe.Pointer(fiber)).Fstack, uint64(8)*libc.Uint64FromInt32((*ObjFiber)(unsafe.Pointer(fiber)).FstackCapacity), uint64(8)*libc.Uint64FromInt32(capacity))
	(*ObjFiber)(unsafe.Pointer(fiber)).FstackCapacity = capacity
	// If the reallocation moves the stack, then we need to recalculate every
	// pointer that points into the old stack to into the same relative distance
	// in the new stack. We have to be a little careful about how these are
	// calculated because pointer subtraction is only well-defined within a
	// single array, hence the slightly redundant-looking arithmetic below.
	if (*ObjFiber)(unsafe.Pointer(fiber)).Fstack != oldStack {
		// Top of the stack.
		if (*WrenVM)(unsafe.Pointer(vm)).FapiStack >= oldStack && (*WrenVM)(unsafe.Pointer(vm)).FapiStack <= (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop {
			(*WrenVM)(unsafe.Pointer(vm)).FapiStack = (*ObjFiber)(unsafe.Pointer(fiber)).Fstack + uintptr((int64((*WrenVM)(unsafe.Pointer(vm)).FapiStack)-int64(oldStack))/8)*8
		}
		// Stack pointer for each call frame.
		i = 0
		for {
			if !(i < (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames) {
				break
			}
			frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr(i)*24
			(*CallFrame)(unsafe.Pointer(frame)).FstackStart = (*ObjFiber)(unsafe.Pointer(fiber)).Fstack + uintptr((int64((*CallFrame)(unsafe.Pointer(frame)).FstackStart)-int64(oldStack))/8)*8
			goto _1
		_1:
			;
			i++
		}
		// Open upvalues.
		upvalue = (*ObjFiber)(unsafe.Pointer(fiber)).FopenUpvalues
		for {
			if !(upvalue != libc.UintptrFromInt32(0)) {
				break
			}
			(*ObjUpvalue)(unsafe.Pointer(upvalue)).Fvalue = (*ObjFiber)(unsafe.Pointer(fiber)).Fstack + uintptr((int64((*ObjUpvalue)(unsafe.Pointer(upvalue)).Fvalue)-int64(oldStack))/8)*8
			goto _2
		_2:
			;
			upvalue = (*ObjUpvalue)(unsafe.Pointer(upvalue)).Fnext
		}
		(*ObjFiber)(unsafe.Pointer(fiber)).FstackTop = (*ObjFiber)(unsafe.Pointer(fiber)).Fstack + uintptr((int64((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop)-int64(oldStack))/8)*8
	}
}

func XwrenNewForeign(tls *libc.TLS, vm uintptr, classObj uintptr, size size_t) (r uintptr) {
	var object uintptr
	_ = object
	object = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(24)+uint64(1)*size)
	initObj(tls, vm, object, int32(OBJ_FOREIGN), classObj)
	// Zero out the bytes.
	libc.Xmemset(tls, object+24, 0, size)
	return object
}

func XwrenNewFunction(tls *libc.TLS, vm uintptr, module uintptr, maxSlots int32) (r uintptr) {
	var debug, fn uintptr
	_, _ = debug, fn
	debug = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(24))
	(*FnDebug)(unsafe.Pointer(debug)).Fname = libc.UintptrFromInt32(0)
	XwrenIntBufferInit(tls, debug+8)
	fn = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(88))
	initObj(tls, vm, fn, int32(OBJ_FN), (*WrenVM)(unsafe.Pointer(vm)).FfnClass)
	XwrenValueBufferInit(tls, fn+40)
	XwrenByteBufferInit(tls, fn+24)
	(*ObjFn)(unsafe.Pointer(fn)).Fmodule = module
	(*ObjFn)(unsafe.Pointer(fn)).FmaxSlots = maxSlots
	(*ObjFn)(unsafe.Pointer(fn)).FnumUpvalues = 0
	(*ObjFn)(unsafe.Pointer(fn)).Farity = 0
	(*ObjFn)(unsafe.Pointer(fn)).Fdebug = debug
	return fn
}

func XwrenFunctionBindName(tls *libc.TLS, vm uintptr, fn uintptr, name uintptr, length int32) {
	(*FnDebug)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fdebug)).Fname = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(1)*libc.Uint64FromInt32(length+libc.Int32FromInt32(1)))
	libc.Xmemcpy(tls, (*FnDebug)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fdebug)).Fname, name, libc.Uint64FromInt32(length))
	*(*uint8)(unsafe.Pointer((*FnDebug)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fdebug)).Fname + uintptr(length))) = uint8('\000')
}

func XwrenNewInstance(tls *libc.TLS, vm uintptr, classObj uintptr) (r Value) {
	var i int32
	var instance uintptr
	_, _ = i, instance
	instance = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(24)+uint64(8)*libc.Uint64FromInt32((*ObjClass)(unsafe.Pointer(classObj)).FnumFields))
	initObj(tls, vm, instance, int32(OBJ_INSTANCE), classObj)
	// Initialize fields to null.
	i = 0
	for {
		if !(i < (*ObjClass)(unsafe.Pointer(classObj)).FnumFields) {
			break
		}
		*(*Value)(unsafe.Pointer(instance + 24 + uintptr(i)*8)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
		goto _1
	_1:
		;
		i++
	}
	return wrenObjectToValue5(tls, instance)
}

func XwrenNewList(tls *libc.TLS, vm uintptr, numElements uint32_t) (r uintptr) {
	var elements, list uintptr
	_, _ = elements, list
	// Allocate this before the list object in case it triggers a GC which would
	// free the list.
	elements = libc.UintptrFromInt32(0)
	if numElements > uint32(0) {
		elements = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(8)*uint64(numElements))
	}
	list = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(40))
	initObj(tls, vm, list, int32(OBJ_LIST), (*WrenVM)(unsafe.Pointer(vm)).FlistClass)
	(*ObjList)(unsafe.Pointer(list)).Felements.Fcapacity = libc.Int32FromUint32(numElements)
	(*ObjList)(unsafe.Pointer(list)).Felements.Fcount = libc.Int32FromUint32(numElements)
	(*ObjList)(unsafe.Pointer(list)).Felements.Fdata = elements
	return list
}

func XwrenListInsert(tls *libc.TLS, vm uintptr, list uintptr, value Value, index uint32_t) {
	var i uint32_t
	_ = i
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPushRoot(tls, vm, uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	}
	// Add a slot at the end of the list.
	XwrenValueBufferWrite(tls, vm, list+24, libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)))
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPopRoot(tls, vm)
	}
	// Shift the existing elements down.
	i = libc.Uint32FromInt32((*ObjList)(unsafe.Pointer(list)).Felements.Fcount - int32(1))
	for {
		if !(i > index) {
			break
		}
		*(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(i)*8)) = *(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(i-uint32(1))*8))
		goto _1
	_1:
		;
		i--
	}
	// Store the new element.
	*(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(index)*8)) = value
}

func XwrenListIndexOf(tls *libc.TLS, vm uintptr, list uintptr, value Value) (r int32) {
	var count, i int32
	var item Value
	_, _, _ = count, i, item
	count = (*ObjList)(unsafe.Pointer(list)).Felements.Fcount
	i = 0
	for {
		if !(i < count) {
			break
		}
		item = *(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(i)*8))
		if XwrenValuesEqual(tls, item, value) != 0 {
			return i
		}
		goto _1
	_1:
		;
		i++
	}
	return -int32(1)
}

func XwrenListRemoveAt(tls *libc.TLS, vm uintptr, list uintptr, index uint32_t) (r Value) {
	var i int32
	var removed Value
	_, _ = i, removed
	removed = *(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(index)*8))
	if removed&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPushRoot(tls, vm, uintptr(removed & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	}
	// Shift items up.
	i = libc.Int32FromUint32(index)
	for {
		if !(i < (*ObjList)(unsafe.Pointer(list)).Felements.Fcount-int32(1)) {
			break
		}
		*(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(i)*8)) = *(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(i+int32(1))*8))
		goto _1
	_1:
		;
		i++
	}
	// If we have too much excess capacity, shrink it.
	if (*ObjList)(unsafe.Pointer(list)).Felements.Fcapacity/int32(GROW_FACTOR) >= (*ObjList)(unsafe.Pointer(list)).Felements.Fcount {
		(*ObjList)(unsafe.Pointer(list)).Felements.Fdata = XwrenReallocate(tls, vm, (*ObjList)(unsafe.Pointer(list)).Felements.Fdata, uint64(8)*libc.Uint64FromInt32((*ObjList)(unsafe.Pointer(list)).Felements.Fcapacity), uint64(8)*libc.Uint64FromInt32((*ObjList)(unsafe.Pointer(list)).Felements.Fcapacity/libc.Int32FromInt32(GROW_FACTOR)))
		(*ObjList)(unsafe.Pointer(list)).Felements.Fcapacity /= int32(GROW_FACTOR)
	}
	if removed&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPopRoot(tls, vm)
	}
	(*ObjList)(unsafe.Pointer(list)).Felements.Fcount--
	return removed
}

func XwrenNewMap(tls *libc.TLS, vm uintptr) (r uintptr) {
	var map1 uintptr
	_ = map1
	map1 = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(40))
	initObj(tls, vm, map1, int32(OBJ_MAP), (*WrenVM)(unsafe.Pointer(vm)).FmapClass)
	(*ObjMap)(unsafe.Pointer(map1)).Fcapacity = uint32(0)
	(*ObjMap)(unsafe.Pointer(map1)).Fcount = uint32(0)
	(*ObjMap)(unsafe.Pointer(map1)).Fentries = libc.UintptrFromInt32(0)
	return map1
}

func hashBits(tls *libc.TLS, hash uint64_t) (r uint32_t) {
	// From v8's ComputeLongHash() which in turn cites:
	// Thomas Wang, Integer Hash Functions.
	// http://www.concentric.net/~Ttwang/tech/inthash.htm
	hash = ^hash + hash<<libc.Int32FromInt32(18) // hash = (hash << 18) - hash - 1;
	hash = hash ^ hash>>libc.Int32FromInt32(31)
	hash = hash * uint64(21) // hash = (hash + (hash << 2)) + (hash << 4);
	hash = hash ^ hash>>libc.Int32FromInt32(11)
	hash = hash + hash<<libc.Int32FromInt32(6)
	hash = hash ^ hash>>libc.Int32FromInt32(22)
	return uint32(hash & libc.Uint64FromInt32(0x3fffffff))
}

// C documentation
//
//	// Generates a hash code for [num].
func hashNumber(tls *libc.TLS, num float64) (r uint32_t) {
	// Hash the raw bits of the value.
	return hashBits(tls, wrenDoubleToBits5(tls, num))
}

// C documentation
//
//	// Generates a hash code for [object].
func hashObject(tls *libc.TLS, object uintptr) (r uint32_t) {
	var fn, range1 uintptr
	_, _ = fn, range1
	switch (*Obj)(unsafe.Pointer(object)).Ftype1 {
	case int32(OBJ_CLASS):
		goto _1
	case int32(OBJ_FN):
		goto _2
	case int32(OBJ_RANGE):
		goto _3
	case int32(OBJ_STRING):
		goto _4
	default:
		goto _5
	}
	goto _6
_1:
	;
	// Classes just use their name.
	return hashObject(tls, (*ObjClass)(unsafe.Pointer(object)).Fname)
	// Allow bare (non-closure) functions so that we can use a map to find
	// existing constants in a function's constant table. This is only used
	// internally. Since user code never sees a non-closure function, they
	// cannot use them as map keys.
_2:
	;
	fn = object
	return hashNumber(tls, float64((*ObjFn)(unsafe.Pointer(fn)).Farity)) ^ hashNumber(tls, float64((*ObjFn)(unsafe.Pointer(fn)).Fcode.Fcount))
_3:
	;
	range1 = object
	return hashNumber(tls, (*ObjRange)(unsafe.Pointer(range1)).Ffrom) ^ hashNumber(tls, (*ObjRange)(unsafe.Pointer(range1)).Fto)
_4:
	;
	return (*ObjString)(unsafe.Pointer(object)).Fhash
_5:
	;
_9:
	;
	goto _8
_8:
	;
	if false1 != 0 {
		goto _9
	}
	goto _7
_7:
	;
	return uint32(0)
_6:
	;
	return r
}

// C documentation
//
//	// Generates a hash code for [value], which must be one of the built-in
//	// immutable types: null, bool, class, num, range, or string.
func hashValue(tls *libc.TLS, value Value) (r uint32_t) {
	// TODO: We'll probably want to randomize this at some point.
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		return hashObject(tls, uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	}
	// Hash the raw bits of the unboxed value.
	return hashBits(tls, value)
}

// C documentation
//
//	// Looks for an entry with [key] in an array of [capacity] [entries].
//	//
//	// If found, sets [result] to point to it and returns `true`. Otherwise,
//	// returns `false` and points [result] to the entry where the key/value pair
//	// should be inserted.
func findEntry(tls *libc.TLS, entries uintptr, capacity uint32_t, key Value, result uintptr) (r uint8) {
	var entry, tombstone, v1 uintptr
	var index, startIndex uint32_t
	_, _, _, _, _ = entry, index, startIndex, tombstone, v1
	// If there is no entry array (an empty map), we definitely won't find it.
	if capacity == uint32(0) {
		return uint8(false1)
	}
	// Figure out where to insert it in the table. Use open addressing and
	// basic linear probing.
	startIndex = hashValue(tls, key) % capacity
	index = startIndex
	// If we pass a tombstone and don't end up finding the key, its entry will
	// be re-used for the insert.
	tombstone = libc.UintptrFromInt32(0)
	// Walk the probe sequence until we've tried every slot.
	for cond := true; cond; cond = index != startIndex {
		entry = entries + uintptr(index)*16
		if (*MapEntry)(unsafe.Pointer(entry)).Fkey == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED)) {
			// If we found an empty slot, the key is not in the table. If we found a
			// slot that contains a deleted key, we have to keep looking.
			if (*MapEntry)(unsafe.Pointer(entry)).Fvalue == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)) {
				// We found an empty slot, so we've reached the end of the probe
				// sequence without finding the key. If we passed a tombstone, then
				// that's where we should insert the item, otherwise, put it here at
				// the end of the sequence.
				if tombstone != libc.UintptrFromInt32(0) {
					v1 = tombstone
				} else {
					v1 = entry
				}
				*(*uintptr)(unsafe.Pointer(result)) = v1
				return uint8(false1)
			} else {
				// We found a tombstone. We need to keep looking in case the key is
				// after it, but we'll use this entry as the insertion point if the
				// key ends up not being found.
				if tombstone == libc.UintptrFromInt32(0) {
					tombstone = entry
				}
			}
		} else {
			if XwrenValuesEqual(tls, (*MapEntry)(unsafe.Pointer(entry)).Fkey, key) != 0 {
				// We found the key.
				*(*uintptr)(unsafe.Pointer(result)) = entry
				return uint8(true1)
			}
		}
		// Try the next slot.
		index = (index + uint32(1)) % capacity
	}
	// If we get here, the table is full of tombstones. Return the first one we
	// found.
	*(*uintptr)(unsafe.Pointer(result)) = tombstone
	return uint8(false1)
}

// C documentation
//
//	// Inserts [key] and [value] in the array of [entries] with the given
//	// [capacity].
//	//
//	// Returns `true` if this is the first time [key] was added to the map.
func insertEntry(tls *libc.TLS, entries uintptr, capacity uint32_t, key Value, value Value) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* entry at bp+0 */ uintptr
	if findEntry(tls, entries, capacity, key, bp) != 0 {
		// Already present, so just replace the value.
		(*MapEntry)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Fvalue = value
		return uint8(false1)
	} else {
		(*MapEntry)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Fkey = key
		(*MapEntry)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Fvalue = value
		return uint8(true1)
	}
	return r
}

// C documentation
//
//	// Updates [map]'s entry array to [capacity].
func resizeMap(tls *libc.TLS, vm uintptr, map1 uintptr, capacity uint32_t) {
	var entries, entry uintptr
	var i, i1 uint32_t
	_, _, _, _ = entries, entry, i, i1
	// Create the new empty hash table.
	entries = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(16)*uint64(capacity))
	i = uint32(0)
	for {
		if !(i < capacity) {
			break
		}
		(*(*MapEntry)(unsafe.Pointer(entries + uintptr(i)*16))).Fkey = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED))
		(*(*MapEntry)(unsafe.Pointer(entries + uintptr(i)*16))).Fvalue = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
		goto _1
	_1:
		;
		i++
	}
	// Re-add the existing entries.
	if (*ObjMap)(unsafe.Pointer(map1)).Fcapacity > uint32(0) {
		i1 = uint32(0)
		for {
			if !(i1 < (*ObjMap)(unsafe.Pointer(map1)).Fcapacity) {
				break
			}
			entry = (*ObjMap)(unsafe.Pointer(map1)).Fentries + uintptr(i1)*16
			// Don't copy empty entries or tombstones.
			if (*MapEntry)(unsafe.Pointer(entry)).Fkey == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED)) {
				goto _2
			}
			insertEntry(tls, entries, capacity, (*MapEntry)(unsafe.Pointer(entry)).Fkey, (*MapEntry)(unsafe.Pointer(entry)).Fvalue)
			goto _2
		_2:
			;
			i1++
		}
	}
	// Replace the array.
	XwrenReallocate(tls, vm, (*ObjMap)(unsafe.Pointer(map1)).Fentries, uint64(0), uint64(0))
	(*ObjMap)(unsafe.Pointer(map1)).Fentries = entries
	(*ObjMap)(unsafe.Pointer(map1)).Fcapacity = capacity
}

func XwrenMapGet(tls *libc.TLS, map1 uintptr, key Value) (r Value) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* entry at bp+0 */ uintptr
	if findEntry(tls, (*ObjMap)(unsafe.Pointer(map1)).Fentries, (*ObjMap)(unsafe.Pointer(map1)).Fcapacity, key, bp) != 0 {
		return (*MapEntry)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Fvalue
	}
	return libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED))
}

func XwrenMapSet(tls *libc.TLS, vm uintptr, map1 uintptr, key Value, value Value) {
	var capacity uint32_t
	_ = capacity
	// If the map is getting too full, make room first.
	if (*ObjMap)(unsafe.Pointer(map1)).Fcount+uint32(1) > (*ObjMap)(unsafe.Pointer(map1)).Fcapacity*uint32(MAP_LOAD_PERCENT)/uint32(100) {
		// Figure out the new hash table size.
		capacity = (*ObjMap)(unsafe.Pointer(map1)).Fcapacity * uint32(GROW_FACTOR)
		if capacity < uint32(MIN_CAPACITY) {
			capacity = uint32(MIN_CAPACITY)
		}
		resizeMap(tls, vm, map1, capacity)
	}
	if insertEntry(tls, (*ObjMap)(unsafe.Pointer(map1)).Fentries, (*ObjMap)(unsafe.Pointer(map1)).Fcapacity, key, value) != 0 {
		// A new key was added.
		(*ObjMap)(unsafe.Pointer(map1)).Fcount++
	}
}

func XwrenMapClear(tls *libc.TLS, vm uintptr, map1 uintptr) {
	XwrenReallocate(tls, vm, (*ObjMap)(unsafe.Pointer(map1)).Fentries, uint64(0), uint64(0))
	(*ObjMap)(unsafe.Pointer(map1)).Fentries = libc.UintptrFromInt32(0)
	(*ObjMap)(unsafe.Pointer(map1)).Fcapacity = uint32(0)
	(*ObjMap)(unsafe.Pointer(map1)).Fcount = uint32(0)
}

func XwrenMapRemoveKey(tls *libc.TLS, vm uintptr, map1 uintptr, key Value) (r Value) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var capacity uint32_t
	var value Value
	var _ /* entry at bp+0 */ uintptr
	_, _ = capacity, value
	if !(findEntry(tls, (*ObjMap)(unsafe.Pointer(map1)).Fentries, (*ObjMap)(unsafe.Pointer(map1)).Fcapacity, key, bp) != 0) {
		return libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	}
	// Remove the entry from the map. Set this value to true, which marks it as a
	// deleted slot. When searching for a key, we will stop on empty slots, but
	// continue past deleted slots.
	value = (*MapEntry)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Fvalue
	(*MapEntry)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Fkey = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED))
	(*MapEntry)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Fvalue = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPushRoot(tls, vm, uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	}
	(*ObjMap)(unsafe.Pointer(map1)).Fcount--
	if (*ObjMap)(unsafe.Pointer(map1)).Fcount == uint32(0) {
		// Removed the last item, so free the array.
		XwrenMapClear(tls, vm, map1)
	} else {
		if (*ObjMap)(unsafe.Pointer(map1)).Fcapacity > uint32(MIN_CAPACITY) && (*ObjMap)(unsafe.Pointer(map1)).Fcount < (*ObjMap)(unsafe.Pointer(map1)).Fcapacity/uint32(GROW_FACTOR)*uint32(MAP_LOAD_PERCENT)/uint32(100) {
			capacity = (*ObjMap)(unsafe.Pointer(map1)).Fcapacity / uint32(GROW_FACTOR)
			if capacity < uint32(MIN_CAPACITY) {
				capacity = uint32(MIN_CAPACITY)
			}
			// The map is getting empty, so shrink the entry array back down.
			// TODO: Should we do this less aggressively than we grow?
			resizeMap(tls, vm, map1, capacity)
		}
	}
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPopRoot(tls, vm)
	}
	return value
}

func XwrenNewModule(tls *libc.TLS, vm uintptr, name uintptr) (r uintptr) {
	var module uintptr
	_ = module
	module = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(64))
	// Modules are never used as first-class objects, so don't need a class.
	initObj(tls, vm, module, int32(OBJ_MODULE), libc.UintptrFromInt32(0))
	XwrenPushRoot(tls, vm, module)
	XwrenSymbolTableInit(tls, module+40)
	XwrenValueBufferInit(tls, module+24)
	(*ObjModule)(unsafe.Pointer(module)).Fname = name
	XwrenPopRoot(tls, vm)
	return module
}

func XwrenNewRange(tls *libc.TLS, vm uintptr, from float64, to float64, isInclusive uint8) (r Value) {
	var range1 uintptr
	_ = range1
	range1 = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(48))
	initObj(tls, vm, range1, int32(OBJ_RANGE), (*WrenVM)(unsafe.Pointer(vm)).FrangeClass)
	(*ObjRange)(unsafe.Pointer(range1)).Ffrom = from
	(*ObjRange)(unsafe.Pointer(range1)).Fto = to
	(*ObjRange)(unsafe.Pointer(range1)).FisInclusive = isInclusive
	return wrenObjectToValue5(tls, range1)
}

// C documentation
//
//	// Creates a new string object with a null-terminated buffer large enough to
//	// hold a string of [length] but does not fill in the bytes.
//	//
//	// The caller is expected to fill in the buffer and then calculate the string's
//	// hash.
func allocateString(tls *libc.TLS, vm uintptr, length size_t) (r uintptr) {
	var string1 uintptr
	_ = string1
	string1 = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(32)+uint64(1)*(length+uint64(1)))
	initObj(tls, vm, string1, int32(OBJ_STRING), (*WrenVM)(unsafe.Pointer(vm)).FstringClass)
	(*ObjString)(unsafe.Pointer(string1)).Flength = libc.Uint32FromInt32(libc.Int32FromUint64(length))
	*(*uint8)(unsafe.Pointer(string1 + 32 + uintptr(length))) = uint8('\000')
	return string1
}

// C documentation
//
//	// Calculates and stores the hash code for [string].
func hashString(tls *libc.TLS, string1 uintptr) {
	var hash, i uint32_t
	_, _ = hash, i
	// FNV-1a hash. See: http://www.isthe.com/chongo/tech/comp/fnv/
	hash = uint32(2166136261)
	// This is O(n) on the length of the string, but we only call this when a new
	// string is created. Since the creation is also O(n) (to copy/initialize all
	// the bytes), we allow this here.
	i = uint32(0)
	for {
		if !(i < (*ObjString)(unsafe.Pointer(string1)).Flength) {
			break
		}
		hash ^= uint32(*(*uint8)(unsafe.Pointer(string1 + 32 + uintptr(i))))
		hash *= uint32(16777619)
		goto _1
	_1:
		;
		i++
	}
	(*ObjString)(unsafe.Pointer(string1)).Fhash = hash
}

func XwrenNewString(tls *libc.TLS, vm uintptr, text uintptr) (r Value) {
	return XwrenNewStringLength(tls, vm, text, libc.Xstrlen(tls, text))
}

func XwrenNewStringLength(tls *libc.TLS, vm uintptr, text uintptr, length size_t) (r Value) {
	var string1 uintptr
	_ = string1
	// Allow NULL if the string is empty since byte buffers don't allocate any
	// characters for a zero-length string.
	string1 = allocateString(tls, vm, length)
	// Copy the string (if given one).
	if length > uint64(0) && text != libc.UintptrFromInt32(0) {
		libc.Xmemcpy(tls, string1+32, text, length)
	}
	hashString(tls, string1)
	return wrenObjectToValue5(tls, string1)
}

func XwrenNewStringFromRange(tls *libc.TLS, vm uintptr, source uintptr, start int32, count uint32_t, step int32) (r Value) {
	var codePoint, index, length int32
	var from, result, to uintptr
	var i, i1 uint32_t
	_, _, _, _, _, _, _, _ = codePoint, from, i, i1, index, length, result, to
	from = source + 32
	length = 0
	i = uint32(0)
	for {
		if !(i < count) {
			break
		}
		length += XwrenUtf8DecodeNumBytes(tls, *(*uint8_t)(unsafe.Pointer(from + uintptr(libc.Uint32FromInt32(start)+i*libc.Uint32FromInt32(step)))))
		goto _1
	_1:
		;
		i++
	}
	result = allocateString(tls, vm, libc.Uint64FromInt32(length))
	*(*uint8)(unsafe.Pointer(result + 32 + uintptr(length))) = uint8('\000')
	to = result + 32
	i1 = uint32(0)
	for {
		if !(i1 < count) {
			break
		}
		index = libc.Int32FromUint32(libc.Uint32FromInt32(start) + i1*libc.Uint32FromInt32(step))
		codePoint = XwrenUtf8Decode(tls, from+uintptr(index), (*ObjString)(unsafe.Pointer(source)).Flength-libc.Uint32FromInt32(index))
		if codePoint != -int32(1) {
			to += uintptr(XwrenUtf8Encode(tls, codePoint, to))
		}
		goto _2
	_2:
		;
		i1++
	}
	hashString(tls, result)
	return wrenObjectToValue5(tls, result)
}

func XwrenNumToString(tls *libc.TLS, vm uintptr, value float64) (r Value) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var length int32
	var _ /* buffer at bp+0 */ [24]uint8
	_ = length
	// Edge case: If the value is NaN or infinity, different versions of libc
	// produce different outputs (some will format it signed and some won't). To
	// get reliable output, handle it ourselves.
	if libc.BoolInt32(__DOUBLE_BITS5(tls, value)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		return XwrenNewStringLength(tls, vm, __ccgo_ts+14496, libc.Uint64FromInt64(4)-libc.Uint64FromInt32(1))
	}
	if libc.BoolInt32(__DOUBLE_BITS5(tls, value)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) == libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		if value > float64(0) {
			return XwrenNewStringLength(tls, vm, __ccgo_ts+14487, libc.Uint64FromInt64(9)-libc.Uint64FromInt32(1))
		} else {
			return XwrenNewStringLength(tls, vm, __ccgo_ts+16251, libc.Uint64FromInt64(10)-libc.Uint64FromInt32(1))
		}
	}
	length = libc.Xsprintf(tls, bp, __ccgo_ts+15336, libc.VaList(bp+32, value))
	return XwrenNewStringLength(tls, vm, bp, libc.Uint64FromInt32(length))
}

func XwrenStringFromCodePoint(tls *libc.TLS, vm uintptr, value int32) (r Value) {
	var length int32
	var string1 uintptr
	_, _ = length, string1
	length = XwrenUtf8EncodeNumBytes(tls, value)
	string1 = allocateString(tls, vm, libc.Uint64FromInt32(length))
	XwrenUtf8Encode(tls, value, string1+32)
	hashString(tls, string1)
	return wrenObjectToValue5(tls, string1)
}

func XwrenStringFromByte(tls *libc.TLS, vm uintptr, value uint8_t) (r Value) {
	var length int32
	var string1 uintptr
	_, _ = length, string1
	length = int32(1)
	string1 = allocateString(tls, vm, libc.Uint64FromInt32(length))
	*(*uint8)(unsafe.Pointer(string1 + 32)) = value
	hashString(tls, string1)
	return wrenObjectToValue5(tls, string1)
}

func XwrenStringFormat(tls *libc.TLS, vm uintptr, format uintptr, va uintptr) (r Value) {
	var argList va_list
	var c, c1, result, start, string1, string11, v3 uintptr
	var length, totalLength size_t
	_, _, _, _, _, _, _, _, _, _ = argList, c, c1, length, result, start, string1, string11, totalLength, v3
	// Calculate the length of the result string. Do this up front so we can
	// create the final string with a single allocation.
	argList = va
	totalLength = uint64(0)
	c = format
	for {
		if !(libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(c))) != int32('\000')) {
			break
		}
		switch libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(c))) {
		case int32('$'):
			totalLength += libc.Xstrlen(tls, libc.VaUintptr(&argList))
		case int32('@'):
			totalLength += uint64((*ObjString)(unsafe.Pointer(uintptr(libc.VaUint64(&argList) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).Flength)
		default:
			// Any other character is interpreted literally.
			totalLength++
		}
		goto _1
	_1:
		;
		c++
	}
	_ = argList
	// Concatenate the string.
	result = allocateString(tls, vm, totalLength)
	argList = va
	start = result + 32
	c1 = format
	for {
		if !(libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(c1))) != int32('\000')) {
			break
		}
		switch libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(c1))) {
		case int32('$'):
			string1 = libc.VaUintptr(&argList)
			length = libc.Xstrlen(tls, string1)
			libc.Xmemcpy(tls, start, string1, length)
			start += uintptr(length)
		case int32('@'):
			string11 = uintptr(libc.VaUint64(&argList) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
			libc.Xmemcpy(tls, start, string11+32, uint64((*ObjString)(unsafe.Pointer(string11)).Flength))
			start += uintptr((*ObjString)(unsafe.Pointer(string11)).Flength)
		default:
			// Any other character is interpreted literally.
			v3 = start
			start++
			*(*uint8)(unsafe.Pointer(v3)) = *(*uint8)(unsafe.Pointer(c1))
		}
		goto _2
	_2:
		;
		c1++
	}
	_ = argList
	hashString(tls, result)
	return wrenObjectToValue5(tls, result)
}

func XwrenStringCodePointAt(tls *libc.TLS, vm uintptr, string1 uintptr, index uint32_t) (r Value) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var codePoint int32
	var _ /* bytes at bp+0 */ [2]uint8
	_ = codePoint
	codePoint = XwrenUtf8Decode(tls, string1+32+uintptr(index), (*ObjString)(unsafe.Pointer(string1)).Flength-index)
	if codePoint == -int32(1) {
		(*(*[2]uint8)(unsafe.Pointer(bp)))[0] = *(*uint8)(unsafe.Pointer(string1 + 32 + uintptr(index)))
		(*(*[2]uint8)(unsafe.Pointer(bp)))[int32(1)] = uint8('\000')
		return XwrenNewStringLength(tls, vm, bp, uint64(1))
	}
	return XwrenStringFromCodePoint(tls, vm, codePoint)
}

// C documentation
//
//	// Uses the Boyer-Moore-Horspool string matching algorithm.
func XwrenStringFind(tls *libc.TLS, haystack uintptr, needle uintptr, start uint32_t) (r uint32_t) {
	var c, c1, lastChar uint8
	var index, index1, index2, needleEnd, range1 uint32_t
	var shift [255]uint32_t
	_, _, _, _, _, _, _, _, _ = c, c1, index, index1, index2, lastChar, needleEnd, range1, shift
	// Edge case: An empty needle is always found.
	if (*ObjString)(unsafe.Pointer(needle)).Flength == uint32(0) {
		return start
	}
	// If the needle goes past the haystack it won't be found.
	if start+(*ObjString)(unsafe.Pointer(needle)).Flength > (*ObjString)(unsafe.Pointer(haystack)).Flength {
		return libc.Uint32FromUint32(0xffffffff)
	}
	// If the startIndex is too far it also won't be found.
	if start >= (*ObjString)(unsafe.Pointer(haystack)).Flength {
		return libc.Uint32FromUint32(0xffffffff)
	}
	needleEnd = (*ObjString)(unsafe.Pointer(needle)).Flength - uint32(1)
	// By default, we assume the character is not the needle at all. In that case
	// case, if a match fails on that character, we can advance one whole needle
	// width since.
	index = uint32(0)
	for {
		if !(index < libc.Uint32FromInt32(libc.Int32FromInt32(UINT8_MAX1))) {
			break
		}
		shift[index] = (*ObjString)(unsafe.Pointer(needle)).Flength
		goto _1
	_1:
		;
		index++
	}
	// Then, for every character in the needle, determine how far it is from the
	// end. If a match fails on that character, we can advance the window such
	// that it the last character in it lines up with the last place we could
	// find it in the needle.
	index1 = uint32(0)
	for {
		if !(index1 < needleEnd) {
			break
		}
		c = *(*uint8)(unsafe.Pointer(needle + 32 + uintptr(index1)))
		shift[c] = needleEnd - index1
		goto _2
	_2:
		;
		index1++
	}
	// Slide the needle across the haystack, looking for the first match or
	// stopping if the needle goes off the end.
	lastChar = *(*uint8)(unsafe.Pointer(needle + 32 + uintptr(needleEnd)))
	range1 = (*ObjString)(unsafe.Pointer(haystack)).Flength - (*ObjString)(unsafe.Pointer(needle)).Flength
	index2 = start
	for {
		if !(index2 <= range1) {
			break
		}
		// Compare the last character in the haystack's window to the last character
		// in the needle. If it matches, see if the whole needle matches.
		c1 = *(*uint8)(unsafe.Pointer(haystack + 32 + uintptr(index2+needleEnd)))
		if libc.Int32FromUint8(lastChar) == libc.Int32FromUint8(c1) && libc.Xmemcmp(tls, haystack+32+uintptr(index2), needle+32, uint64(needleEnd)) == 0 {
			// Found a match.
			return index2
		}
		// Otherwise, slide the needle forward.
		index2 += shift[c1]
		goto _3
	_3:
	}
	// Not found.
	return libc.Uint32FromUint32(0xffffffff)
}

func XwrenNewUpvalue(tls *libc.TLS, vm uintptr, value uintptr) (r uintptr) {
	var upvalue uintptr
	_ = upvalue
	upvalue = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(48))
	// Upvalues are never used as first-class objects, so don't need a class.
	initObj(tls, vm, upvalue, int32(OBJ_UPVALUE), libc.UintptrFromInt32(0))
	(*ObjUpvalue)(unsafe.Pointer(upvalue)).Fvalue = value
	(*ObjUpvalue)(unsafe.Pointer(upvalue)).Fclosed = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	(*ObjUpvalue)(unsafe.Pointer(upvalue)).Fnext = libc.UintptrFromInt32(0)
	return upvalue
}

func XwrenGrayObj(tls *libc.TLS, vm uintptr, obj uintptr) {
	var v1 int32
	var v2 uintptr
	_, _ = v1, v2
	if obj == libc.UintptrFromInt32(0) {
		return
	}
	// Stop if the object is already darkened so we don't get stuck in a cycle.
	if (*Obj)(unsafe.Pointer(obj)).FisDark != 0 {
		return
	}
	// It's been reached.
	(*Obj)(unsafe.Pointer(obj)).FisDark = uint8(true1)
	// Add it to the gray list so it can be recursively explored for
	// more marks later.
	if (*WrenVM)(unsafe.Pointer(vm)).FgrayCount >= (*WrenVM)(unsafe.Pointer(vm)).FgrayCapacity {
		(*WrenVM)(unsafe.Pointer(vm)).FgrayCapacity = (*WrenVM)(unsafe.Pointer(vm)).FgrayCount * int32(2)
		(*WrenVM)(unsafe.Pointer(vm)).Fgray = (*(*func(*libc.TLS, uintptr, size_t, uintptr) uintptr)(unsafe.Pointer(&struct{ uintptr }{(*WrenVM)(unsafe.Pointer(vm)).Fconfig.FreallocateFn})))(tls, (*WrenVM)(unsafe.Pointer(vm)).Fgray, libc.Uint64FromInt32((*WrenVM)(unsafe.Pointer(vm)).FgrayCapacity)*uint64(8), (*WrenVM)(unsafe.Pointer(vm)).Fconfig.FuserData)
	}
	v2 = vm + 144
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2))++
	*(*uintptr)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Fgray + uintptr(v1)*8)) = obj
}

func XwrenGrayValue(tls *libc.TLS, vm uintptr, value Value) {
	if !(value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) {
		return
	}
	XwrenGrayObj(tls, vm, uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
}

func XwrenGrayBuffer(tls *libc.TLS, vm uintptr, buffer uintptr) {
	var i int32
	_ = i
	i = 0
	for {
		if !(i < (*ValueBuffer)(unsafe.Pointer(buffer)).Fcount) {
			break
		}
		XwrenGrayValue(tls, vm, *(*Value)(unsafe.Pointer((*ValueBuffer)(unsafe.Pointer(buffer)).Fdata + uintptr(i)*8)))
		goto _1
	_1:
		;
		i++
	}
}

func blackenClass(tls *libc.TLS, vm uintptr, classObj uintptr) {
	var i int32
	_ = i
	// The metaclass.
	XwrenGrayObj(tls, vm, (*ObjClass)(unsafe.Pointer(classObj)).Fobj.FclassObj)
	// The superclass.
	XwrenGrayObj(tls, vm, (*ObjClass)(unsafe.Pointer(classObj)).Fsuperclass)
	// Method function objects.
	i = 0
	for {
		if !(i < (*ObjClass)(unsafe.Pointer(classObj)).Fmethods.Fcount) {
			break
		}
		if (*(*Method)(unsafe.Pointer((*ObjClass)(unsafe.Pointer(classObj)).Fmethods.Fdata + uintptr(i)*16))).Ftype1 == int32(METHOD_BLOCK) {
			XwrenGrayObj(tls, vm, *(*uintptr)(unsafe.Pointer((*ObjClass)(unsafe.Pointer(classObj)).Fmethods.Fdata + uintptr(i)*16 + 8)))
		}
		goto _1
	_1:
		;
		i++
	}
	XwrenGrayObj(tls, vm, (*ObjClass)(unsafe.Pointer(classObj)).Fname)
	if !((*ObjClass)(unsafe.Pointer(classObj)).Fattributes == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))) {
		XwrenGrayObj(tls, vm, uintptr((*ObjClass)(unsafe.Pointer(classObj)).Fattributes & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	}
	// Keep track of how much memory is still in use.
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(72)
	*(*size_t)(unsafe.Pointer(vm + 112)) += libc.Uint64FromInt32((*ObjClass)(unsafe.Pointer(classObj)).Fmethods.Fcapacity) * uint64(16)
}

func blackenClosure(tls *libc.TLS, vm uintptr, closure uintptr) {
	var i int32
	_ = i
	// Mark the function.
	XwrenGrayObj(tls, vm, (*ObjClosure)(unsafe.Pointer(closure)).Ffn)
	// Mark the upvalues.
	i = 0
	for {
		if !(i < (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).FnumUpvalues) {
			break
		}
		XwrenGrayObj(tls, vm, *(*uintptr)(unsafe.Pointer(closure + 32 + uintptr(i)*8)))
		goto _1
	_1:
		;
		i++
	}
	// Keep track of how much memory is still in use.
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(32)
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(8) * libc.Uint64FromInt32((*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).FnumUpvalues)
}

func blackenFiber(tls *libc.TLS, vm uintptr, fiber uintptr) {
	var i int32
	var slot, upvalue uintptr
	_, _, _ = i, slot, upvalue
	// Stack functions.
	i = 0
	for {
		if !(i < (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames) {
			break
		}
		XwrenGrayObj(tls, vm, (*(*CallFrame)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr(i)*24))).Fclosure)
		goto _1
	_1:
		;
		i++
	}
	// Stack variables.
	slot = (*ObjFiber)(unsafe.Pointer(fiber)).Fstack
	for {
		if !(slot < (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop) {
			break
		}
		XwrenGrayValue(tls, vm, *(*Value)(unsafe.Pointer(slot)))
		goto _2
	_2:
		;
		slot += 8
	}
	// Open upvalues.
	upvalue = (*ObjFiber)(unsafe.Pointer(fiber)).FopenUpvalues
	for upvalue != libc.UintptrFromInt32(0) {
		XwrenGrayObj(tls, vm, upvalue)
		upvalue = (*ObjUpvalue)(unsafe.Pointer(upvalue)).Fnext
	}
	// The caller.
	XwrenGrayObj(tls, vm, (*ObjFiber)(unsafe.Pointer(fiber)).Fcaller)
	XwrenGrayValue(tls, vm, (*ObjFiber)(unsafe.Pointer(fiber)).Ferror1)
	// Keep track of how much memory is still in use.
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(96)
	*(*size_t)(unsafe.Pointer(vm + 112)) += libc.Uint64FromInt32((*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity) * uint64(24)
	*(*size_t)(unsafe.Pointer(vm + 112)) += libc.Uint64FromInt32((*ObjFiber)(unsafe.Pointer(fiber)).FstackCapacity) * uint64(8)
}

func blackenFn(tls *libc.TLS, vm uintptr, fn uintptr) {
	// Mark the constants.
	XwrenGrayBuffer(tls, vm, fn+40)
	// Mark the module it belongs to, in case it's been unloaded.
	XwrenGrayObj(tls, vm, (*ObjFn)(unsafe.Pointer(fn)).Fmodule)
	// Keep track of how much memory is still in use.
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(88)
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(1) * libc.Uint64FromInt32((*ObjFn)(unsafe.Pointer(fn)).Fcode.Fcapacity)
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(8) * libc.Uint64FromInt32((*ObjFn)(unsafe.Pointer(fn)).Fconstants.Fcapacity)
	// The debug line number buffer.
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(4) * libc.Uint64FromInt32((*ObjFn)(unsafe.Pointer(fn)).Fcode.Fcapacity)
	// TODO: What about the function name?
}

func blackenForeign(tls *libc.TLS, vm uintptr, foreign uintptr) {
	// TODO: Keep track of how much memory the foreign object uses. We can store
	// this in each foreign object, but it will balloon the size. We may not want
	// that much overhead. One option would be to let the foreign class register
	// a C function that returns a size for the object. That way the VM doesn't
	// always have to explicitly store it.
}

func blackenInstance(tls *libc.TLS, vm uintptr, instance uintptr) {
	var i int32
	_ = i
	XwrenGrayObj(tls, vm, (*ObjInstance)(unsafe.Pointer(instance)).Fobj.FclassObj)
	// Mark the fields.
	i = 0
	for {
		if !(i < (*ObjClass)(unsafe.Pointer((*ObjInstance)(unsafe.Pointer(instance)).Fobj.FclassObj)).FnumFields) {
			break
		}
		XwrenGrayValue(tls, vm, *(*Value)(unsafe.Pointer(instance + 24 + uintptr(i)*8)))
		goto _1
	_1:
		;
		i++
	}
	// Keep track of how much memory is still in use.
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(24)
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(8) * libc.Uint64FromInt32((*ObjClass)(unsafe.Pointer((*ObjInstance)(unsafe.Pointer(instance)).Fobj.FclassObj)).FnumFields)
}

func blackenList(tls *libc.TLS, vm uintptr, list uintptr) {
	// Mark the elements.
	XwrenGrayBuffer(tls, vm, list+24)
	// Keep track of how much memory is still in use.
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(40)
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(8) * libc.Uint64FromInt32((*ObjList)(unsafe.Pointer(list)).Felements.Fcapacity)
}

func blackenMap(tls *libc.TLS, vm uintptr, map1 uintptr) {
	var entry uintptr
	var i uint32_t
	_, _ = entry, i
	// Mark the entries.
	i = uint32(0)
	for {
		if !(i < (*ObjMap)(unsafe.Pointer(map1)).Fcapacity) {
			break
		}
		entry = (*ObjMap)(unsafe.Pointer(map1)).Fentries + uintptr(i)*16
		if (*MapEntry)(unsafe.Pointer(entry)).Fkey == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED)) {
			goto _1
		}
		XwrenGrayValue(tls, vm, (*MapEntry)(unsafe.Pointer(entry)).Fkey)
		XwrenGrayValue(tls, vm, (*MapEntry)(unsafe.Pointer(entry)).Fvalue)
		goto _1
	_1:
		;
		i++
	}
	// Keep track of how much memory is still in use.
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(40)
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(16) * uint64((*ObjMap)(unsafe.Pointer(map1)).Fcapacity)
}

func blackenModule(tls *libc.TLS, vm uintptr, module uintptr) {
	var i int32
	_ = i
	// Top-level variables.
	i = 0
	for {
		if !(i < (*ObjModule)(unsafe.Pointer(module)).Fvariables.Fcount) {
			break
		}
		XwrenGrayValue(tls, vm, *(*Value)(unsafe.Pointer((*ObjModule)(unsafe.Pointer(module)).Fvariables.Fdata + uintptr(i)*8)))
		goto _1
	_1:
		;
		i++
	}
	XwrenBlackenSymbolTable(tls, vm, module+40)
	XwrenGrayObj(tls, vm, (*ObjModule)(unsafe.Pointer(module)).Fname)
	// Keep track of how much memory is still in use.
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(64)
}

func blackenRange(tls *libc.TLS, vm uintptr, range1 uintptr) {
	// Keep track of how much memory is still in use.
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(48)
}

func blackenString(tls *libc.TLS, vm uintptr, string1 uintptr) {
	// Keep track of how much memory is still in use.
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(32) + uint64((*ObjString)(unsafe.Pointer(string1)).Flength) + uint64(1)
}

func blackenUpvalue(tls *libc.TLS, vm uintptr, upvalue uintptr) {
	// Mark the closed-over object (in case it is closed).
	XwrenGrayValue(tls, vm, (*ObjUpvalue)(unsafe.Pointer(upvalue)).Fclosed)
	// Keep track of how much memory is still in use.
	*(*size_t)(unsafe.Pointer(vm + 112)) += uint64(48)
}

func blackenObject(tls *libc.TLS, vm uintptr, obj uintptr) {
	// Traverse the object's fields.
	switch (*Obj)(unsafe.Pointer(obj)).Ftype1 {
	case int32(OBJ_CLASS):
		blackenClass(tls, vm, obj)
	case int32(OBJ_CLOSURE):
		blackenClosure(tls, vm, obj)
	case int32(OBJ_FIBER):
		blackenFiber(tls, vm, obj)
	case int32(OBJ_FN):
		blackenFn(tls, vm, obj)
	case int32(OBJ_FOREIGN):
		blackenForeign(tls, vm, obj)
	case int32(OBJ_INSTANCE):
		blackenInstance(tls, vm, obj)
	case int32(OBJ_LIST):
		blackenList(tls, vm, obj)
	case int32(OBJ_MAP):
		blackenMap(tls, vm, obj)
	case int32(OBJ_MODULE):
		blackenModule(tls, vm, obj)
	case int32(OBJ_RANGE):
		blackenRange(tls, vm, obj)
	case int32(OBJ_STRING):
		blackenString(tls, vm, obj)
	case int32(OBJ_UPVALUE):
		blackenUpvalue(tls, vm, obj)
		break
	}
}

func XwrenBlackenObjects(tls *libc.TLS, vm uintptr) {
	var obj, v2 uintptr
	var v1 int32
	_, _, _ = obj, v1, v2
	for (*WrenVM)(unsafe.Pointer(vm)).FgrayCount > 0 {
		v2 = vm + 144
		*(*int32)(unsafe.Pointer(v2))--
		v1 = *(*int32)(unsafe.Pointer(v2))
		// Pop an item from the gray stack.
		obj = *(*uintptr)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Fgray + uintptr(v1)*8))
		blackenObject(tls, vm, obj)
	}
}

func XwrenFreeObj(tls *libc.TLS, vm uintptr, obj uintptr) {
	var fiber, fn uintptr
	_, _ = fiber, fn
	switch (*Obj)(unsafe.Pointer(obj)).Ftype1 {
	case int32(OBJ_CLASS):
		XwrenMethodBufferClear(tls, vm, obj+40)
	case int32(OBJ_FIBER):
		fiber = obj
		XwrenReallocate(tls, vm, (*ObjFiber)(unsafe.Pointer(fiber)).Fframes, uint64(0), uint64(0))
		XwrenReallocate(tls, vm, (*ObjFiber)(unsafe.Pointer(fiber)).Fstack, uint64(0), uint64(0))
	case int32(OBJ_FN):
		fn = obj
		XwrenValueBufferClear(tls, vm, fn+40)
		XwrenByteBufferClear(tls, vm, fn+24)
		XwrenIntBufferClear(tls, vm, (*ObjFn)(unsafe.Pointer(fn)).Fdebug+8)
		XwrenReallocate(tls, vm, (*FnDebug)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fdebug)).Fname, uint64(0), uint64(0))
		XwrenReallocate(tls, vm, (*ObjFn)(unsafe.Pointer(fn)).Fdebug, uint64(0), uint64(0))
	case int32(OBJ_FOREIGN):
		XwrenFinalizeForeign(tls, vm, obj)
	case int32(OBJ_LIST):
		XwrenValueBufferClear(tls, vm, obj+24)
	case int32(OBJ_MAP):
		XwrenReallocate(tls, vm, (*ObjMap)(unsafe.Pointer(obj)).Fentries, uint64(0), uint64(0))
	case int32(OBJ_MODULE):
		XwrenSymbolTableClear(tls, vm, obj+40)
		XwrenValueBufferClear(tls, vm, obj+24)
	case int32(OBJ_CLOSURE):
		fallthrough
	case int32(OBJ_INSTANCE):
		fallthrough
	case int32(OBJ_RANGE):
		fallthrough
	case int32(OBJ_STRING):
		fallthrough
	case int32(OBJ_UPVALUE):
		break
	}
	XwrenReallocate(tls, vm, obj, uint64(0), uint64(0))
}

func XwrenGetClass(tls *libc.TLS, vm uintptr, value Value) (r uintptr) {
	return wrenGetClassInline5(tls, vm, value)
}

func XwrenValuesEqual(tls *libc.TLS, a Value, b Value) (r uint8) {
	var aObj, aRange, aString, bObj, bRange, bString uintptr
	_, _, _, _, _, _ = aObj, aRange, aString, bObj, bRange, bString
	if wrenValuesSame5(tls, a, b) != 0 {
		return uint8(true1)
	}
	// If we get here, it's only possible for two heap-allocated immutable objects
	// to be equal.
	if !(a&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) || !(b&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) {
		return uint8(false1)
	}
	aObj = uintptr(a & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	bObj = uintptr(b & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// Must be the same type.
	if (*Obj)(unsafe.Pointer(aObj)).Ftype1 != (*Obj)(unsafe.Pointer(bObj)).Ftype1 {
		return uint8(false1)
	}
	switch (*Obj)(unsafe.Pointer(aObj)).Ftype1 {
	case int32(OBJ_RANGE):
		aRange = aObj
		bRange = bObj
		return libc.BoolUint8((*ObjRange)(unsafe.Pointer(aRange)).Ffrom == (*ObjRange)(unsafe.Pointer(bRange)).Ffrom && (*ObjRange)(unsafe.Pointer(aRange)).Fto == (*ObjRange)(unsafe.Pointer(bRange)).Fto && (*ObjRange)(unsafe.Pointer(aRange)).FisInclusive == (*ObjRange)(unsafe.Pointer(bRange)).FisInclusive)
	case int32(OBJ_STRING):
		aString = aObj
		bString = bObj
		return libc.BoolUint8((*ObjString)(unsafe.Pointer(aString)).Fhash == (*ObjString)(unsafe.Pointer(bString)).Fhash && wrenStringEqualsCString5(tls, aString, bString+32, uint64((*ObjString)(unsafe.Pointer(bString)).Flength)) != 0)
	default:
		// All other types are only equal if they are same, which they aren't if
		// we get here.
		return uint8(false1)
	}
	return r
}

const UINT8_MAX2 = 0xff

func __FLOAT_BITS6(tls *libc.TLS, __f float32) (r uint32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint32
		F__f float32
	}
	*(*float32)(unsafe.Pointer(bp)) = __f
	return *(*uint32)(unsafe.Pointer(bp))
}

func __DOUBLE_BITS6(tls *libc.TLS, __f float64) (r uint64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint64
		F__f float64
	}
	*(*float64)(unsafe.Pointer(bp)) = __f
	return *(*uint64)(unsafe.Pointer(bp))
}

func __islessf6(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS6(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS6(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __isless6(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS6(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS6(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessl6(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS6(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS6(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessequalf6(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS6(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS6(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequal6(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS6(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS6(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequall6(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS6(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS6(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessgreaterf6(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS6(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS6(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreater6(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS6(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS6(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreaterl6(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS6(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS6(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __isgreaterf6(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS6(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS6(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreater6(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS6(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS6(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterl6(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS6(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS6(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterequalf6(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS6(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS6(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequal6(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS6(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS6(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequall6(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS6(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS6(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func wrenDoubleFromBits6(tls *libc.TLS, bits uint64_t) (r float64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*uint64_t)(unsafe.Pointer(bp)) = bits
	return *(*float64)(unsafe.Pointer(bp))
}

func wrenDoubleToBits6(tls *libc.TLS, num float64) (r uint64_t) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*float64)(unsafe.Pointer(bp)) = num
	return *(*uint64_t)(unsafe.Pointer(bp))
}

func wrenAppendCallFrame6(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, stackStart uintptr) {
	var frame, v2 uintptr
	var v1 int32
	_, _, _ = frame, v1, v2
	v2 = fiber + 56
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2))++
	frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr(v1)*24
	(*CallFrame)(unsafe.Pointer(frame)).FstackStart = stackStart
	(*CallFrame)(unsafe.Pointer(frame)).Fclosure = closure
	(*CallFrame)(unsafe.Pointer(frame)).Fip = (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).Fcode.Fdata
}

func wrenHasError6(tls *libc.TLS, fiber uintptr) (r uint8) {
	return libc.BoolUint8(!((*ObjFiber)(unsafe.Pointer(fiber)).Ferror1 == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))))
}

func wrenStringEqualsCString6(tls *libc.TLS, a uintptr, b uintptr, length size_t) (r uint8) {
	return libc.BoolUint8(uint64((*ObjString)(unsafe.Pointer(a)).Flength) == length && libc.Xmemcmp(tls, a+32, b, length) == 0)
}

func wrenValuesSame6(tls *libc.TLS, a Value, b Value) (r uint8) {
	return libc.BoolUint8(a == b)
}

func wrenIsBool6(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)))
}

func wrenIsObjType6(tls *libc.TLS, value Value, type1 ObjType) (r uint8) {
	return libc.BoolUint8(value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) && (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Ftype1 == type1)
}

func wrenObjectToValue6(tls *libc.TLS, obj uintptr) (r Value) {
	return libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000) | uint64(obj)
}

func wrenValueToNum6(tls *libc.TLS, value Value) (r float64) {
	return wrenDoubleFromBits6(tls, value)
}

func wrenNumToValue6(tls *libc.TLS, num float64) (r Value) {
	return wrenDoubleToBits6(tls, num)
}

func wrenMapIsValidKey6(tls *libc.TLS, arg Value) (r uint8) {
	return libc.BoolUint8(wrenIsBool6(tls, arg) != 0 || wrenIsObjType6(tls, arg, int32(OBJ_CLASS)) != 0 || arg == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) || arg&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) || wrenIsObjType6(tls, arg, int32(OBJ_RANGE)) != 0 || wrenIsObjType6(tls, arg, int32(OBJ_STRING)) != 0)
}

func wrenCallFunction6(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, numArgs int32) {
	var max, needed, stackSize int32
	_, _, _ = max, needed, stackSize
	if (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames+int32(1) > (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity {
		max = (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity * int32(2)
		(*ObjFiber)(unsafe.Pointer(fiber)).Fframes = XwrenReallocate(tls, vm, (*ObjFiber)(unsafe.Pointer(fiber)).Fframes, uint64(24)*libc.Uint64FromInt32((*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity), uint64(24)*libc.Uint64FromInt32(max))
		(*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity = max
	}
	stackSize = int32((int64((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop) - int64((*ObjFiber)(unsafe.Pointer(fiber)).Fstack)) / 8)
	needed = stackSize + (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).FmaxSlots
	XwrenEnsureStack(tls, vm, fiber, needed)
	wrenAppendCallFrame6(tls, vm, fiber, closure, (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop-uintptr(numArgs)*8)
}

func wrenGetClassInline6(tls *libc.TLS, vm uintptr, value Value) (r uintptr) {
	if value&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	}
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		return (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).FclassObj
	}
	switch libc.Int32FromUint64(value & libc.Uint64FromInt32(libc.Int32FromInt32(MASK_TAG))) {
	case int32(TAG_FALSE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case TAG_NAN:
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	case int32(TAG_NULL):
		return (*WrenVM)(unsafe.Pointer(vm)).FnullClass
	case int32(TAG_TRUE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case int32(TAG_UNDEFINED):
		libc.X__builtin_unreachable(tls)
	}
	libc.X__builtin_unreachable(tls)
	return libc.UintptrFromInt32(0)
}

func wrenIsLocalName6(tls *libc.TLS, name uintptr) (r uint8) {
	return libc.BoolUint8(libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) >= int32('a') && libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) <= int32('z'))
}

func wrenIsFalsyValue6(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)))
}

// C documentation
//
//	// The behavior of realloc() when the size is 0 is implementation defined. It
//	// may return a non-NULL pointer which must not be dereferenced but nevertheless
//	// should be freed. To prevent that, we avoid calling realloc() with a zero
//	// size.
func defaultReallocate(tls *libc.TLS, ptr uintptr, newSize size_t, _1 uintptr) (r uintptr) {
	if newSize == uint64(0) {
		libc.Xfree(tls, ptr)
		return libc.UintptrFromInt32(0)
	}
	return libc.Xrealloc(tls, ptr, newSize)
}

func XwrenGetVersionNumber(tls *libc.TLS) (r int32) {
	return libc.Int32FromInt32(WREN_VERSION_MAJOR)*libc.Int32FromInt32(1000000) + libc.Int32FromInt32(WREN_VERSION_MINOR)*libc.Int32FromInt32(1000) + libc.Int32FromInt32(WREN_VERSION_PATCH)
}

func XwrenInitConfiguration(tls *libc.TLS, config uintptr) {
	(*WrenConfiguration)(unsafe.Pointer(config)).FreallocateFn = __ccgo_fp(defaultReallocate)
	(*WrenConfiguration)(unsafe.Pointer(config)).FresolveModuleFn = libc.UintptrFromInt32(0)
	(*WrenConfiguration)(unsafe.Pointer(config)).FloadModuleFn = libc.UintptrFromInt32(0)
	(*WrenConfiguration)(unsafe.Pointer(config)).FbindForeignMethodFn = libc.UintptrFromInt32(0)
	(*WrenConfiguration)(unsafe.Pointer(config)).FbindForeignClassFn = libc.UintptrFromInt32(0)
	(*WrenConfiguration)(unsafe.Pointer(config)).FwriteFn = libc.UintptrFromInt32(0)
	(*WrenConfiguration)(unsafe.Pointer(config)).FerrorFn = libc.UintptrFromInt32(0)
	(*WrenConfiguration)(unsafe.Pointer(config)).FinitialHeapSize = libc.Uint64FromInt32(libc.Int32FromInt32(1024) * libc.Int32FromInt32(1024) * libc.Int32FromInt32(10))
	(*WrenConfiguration)(unsafe.Pointer(config)).FminHeapSize = libc.Uint64FromInt32(libc.Int32FromInt32(1024) * libc.Int32FromInt32(1024))
	(*WrenConfiguration)(unsafe.Pointer(config)).FheapGrowthPercent = int32(50)
	(*WrenConfiguration)(unsafe.Pointer(config)).FuserData = libc.UintptrFromInt32(0)
}

func XwrenNewVM(tls *libc.TLS, config uintptr) (r uintptr) {
	var reallocate, v1 WrenReallocateFn
	var userData, vm uintptr
	_, _, _, _ = reallocate, userData, vm, v1
	reallocate = __ccgo_fp(defaultReallocate)
	userData = libc.UintptrFromInt32(0)
	if config != libc.UintptrFromInt32(0) {
		userData = (*WrenConfiguration)(unsafe.Pointer(config)).FuserData
		if (*WrenConfiguration)(unsafe.Pointer(config)).FreallocateFn != 0 {
			v1 = (*WrenConfiguration)(unsafe.Pointer(config)).FreallocateFn
		} else {
			v1 = __ccgo_fp(defaultReallocate)
		}
		reallocate = v1
	}
	vm = (*(*func(*libc.TLS, uintptr, size_t, uintptr) uintptr)(unsafe.Pointer(&struct{ uintptr }{reallocate})))(tls, libc.UintptrFromInt32(0), uint64(352), userData)
	libc.Xmemset(tls, vm, 0, uint64(352))
	// Copy the configuration if given one.
	if config != libc.UintptrFromInt32(0) {
		libc.Xmemcpy(tls, vm+240, config, uint64(88))
		// We choose to set this after copying,
		// rather than modifying the user config pointer
		(*WrenVM)(unsafe.Pointer(vm)).Fconfig.FreallocateFn = reallocate
	} else {
		XwrenInitConfiguration(tls, vm+240)
	}
	// TODO: Should we allocate and free this during a GC?
	(*WrenVM)(unsafe.Pointer(vm)).FgrayCount = 0
	// TODO: Tune this.
	(*WrenVM)(unsafe.Pointer(vm)).FgrayCapacity = int32(4)
	(*WrenVM)(unsafe.Pointer(vm)).Fgray = (*(*func(*libc.TLS, uintptr, size_t, uintptr) uintptr)(unsafe.Pointer(&struct{ uintptr }{reallocate})))(tls, libc.UintptrFromInt32(0), libc.Uint64FromInt32((*WrenVM)(unsafe.Pointer(vm)).FgrayCapacity)*uint64(8), userData)
	(*WrenVM)(unsafe.Pointer(vm)).FnextGC = (*WrenVM)(unsafe.Pointer(vm)).Fconfig.FinitialHeapSize
	XwrenSymbolTableInit(tls, vm+336)
	(*WrenVM)(unsafe.Pointer(vm)).Fmodules = XwrenNewMap(tls, vm)
	XwrenInitializeCore(tls, vm)
	return vm
}

func XwrenFreeVM(tls *libc.TLS, vm uintptr) {
	var next, obj uintptr
	_, _ = next, obj
	// Free all of the GC objects.
	obj = (*WrenVM)(unsafe.Pointer(vm)).Ffirst
	for obj != libc.UintptrFromInt32(0) {
		next = (*Obj)(unsafe.Pointer(obj)).Fnext
		XwrenFreeObj(tls, vm, obj)
		obj = next
	}
	// Free up the GC gray set.
	(*WrenVM)(unsafe.Pointer(vm)).Fgray = (*(*func(*libc.TLS, uintptr, size_t, uintptr) uintptr)(unsafe.Pointer(&struct{ uintptr }{(*WrenVM)(unsafe.Pointer(vm)).Fconfig.FreallocateFn})))(tls, (*WrenVM)(unsafe.Pointer(vm)).Fgray, uint64(0), (*WrenVM)(unsafe.Pointer(vm)).Fconfig.FuserData)
	// Tell the user if they didn't free any handles. We don't want to just free
	// them here because the host app may still have pointers to them that they
	// may try to use. Better to tell them about the bug early.
	XwrenSymbolTableClear(tls, vm, vm+336)
	XwrenReallocate(tls, vm, vm, uint64(0), uint64(0))
}

func XwrenCollectGarbage(tls *libc.TLS, vm uintptr) {
	var handle, obj, unreached uintptr
	var i int32
	_, _, _, _ = handle, i, obj, unreached
	// Mark all reachable objects.
	// Reset this. As we mark objects, their size will be counted again so that
	// we can track how much memory is in use without needing to know the size
	// of each *freed* object.
	//
	// This is important because when freeing an unmarked object, we don't always
	// know how much memory it is using. For example, when freeing an instance,
	// we need to know its class to know how big it is, but its class may have
	// already been freed.
	(*WrenVM)(unsafe.Pointer(vm)).FbytesAllocated = uint64(0)
	XwrenGrayObj(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).Fmodules)
	// Temporary roots.
	i = 0
	for {
		if !(i < (*WrenVM)(unsafe.Pointer(vm)).FnumTempRoots) {
			break
		}
		XwrenGrayObj(tls, vm, *(*uintptr)(unsafe.Pointer(vm + 152 + uintptr(i)*8)))
		goto _1
	_1:
		;
		i++
	}
	// The current fiber.
	XwrenGrayObj(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).Ffiber)
	// The handles.
	handle = (*WrenVM)(unsafe.Pointer(vm)).Fhandles
	for {
		if !(handle != libc.UintptrFromInt32(0)) {
			break
		}
		XwrenGrayValue(tls, vm, (*WrenHandle)(unsafe.Pointer(handle)).Fvalue)
		goto _2
	_2:
		;
		handle = (*WrenHandle)(unsafe.Pointer(handle)).Fnext
	}
	// Any object the compiler is using (if there is one).
	if (*WrenVM)(unsafe.Pointer(vm)).Fcompiler != libc.UintptrFromInt32(0) {
		XwrenMarkCompiler(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).Fcompiler)
	}
	// Method names.
	XwrenBlackenSymbolTable(tls, vm, vm+336)
	// Now that we have grayed the roots, do a depth-first search over all of the
	// reachable objects.
	XwrenBlackenObjects(tls, vm)
	// Collect the white objects.
	obj = vm + 128
	for *(*uintptr)(unsafe.Pointer(obj)) != libc.UintptrFromInt32(0) {
		if !((*Obj)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(obj)))).FisDark != 0) {
			// This object wasn't reached, so remove it from the list and free it.
			unreached = *(*uintptr)(unsafe.Pointer(obj))
			*(*uintptr)(unsafe.Pointer(obj)) = (*Obj)(unsafe.Pointer(unreached)).Fnext
			XwrenFreeObj(tls, vm, unreached)
		} else {
			// This object was reached, so unmark it (for the next GC) and move on to
			// the next.
			(*Obj)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(obj)))).FisDark = uint8(false1)
			obj = *(*uintptr)(unsafe.Pointer(obj)) + 16
		}
	}
	// Calculate the next gc point, this is the current allocation plus
	// a configured percentage of the current allocation.
	(*WrenVM)(unsafe.Pointer(vm)).FnextGC = (*WrenVM)(unsafe.Pointer(vm)).FbytesAllocated + (*WrenVM)(unsafe.Pointer(vm)).FbytesAllocated*libc.Uint64FromInt32((*WrenVM)(unsafe.Pointer(vm)).Fconfig.FheapGrowthPercent)/uint64(100)
	if (*WrenVM)(unsafe.Pointer(vm)).FnextGC < (*WrenVM)(unsafe.Pointer(vm)).Fconfig.FminHeapSize {
		(*WrenVM)(unsafe.Pointer(vm)).FnextGC = (*WrenVM)(unsafe.Pointer(vm)).Fconfig.FminHeapSize
	}
}

func XwrenReallocate(tls *libc.TLS, vm uintptr, memory uintptr, oldSize size_t, newSize size_t) (r uintptr) {
	// If new bytes are being allocated, add them to the total count. If objects
	// are being completely deallocated, we don't track that (since we don't
	// track the original size). Instead, that will be handled while marking
	// during the next GC.
	*(*size_t)(unsafe.Pointer(vm + 112)) += newSize - oldSize
	if newSize > uint64(0) && (*WrenVM)(unsafe.Pointer(vm)).FbytesAllocated > (*WrenVM)(unsafe.Pointer(vm)).FnextGC {
		XwrenCollectGarbage(tls, vm)
	}
	return (*(*func(*libc.TLS, uintptr, size_t, uintptr) uintptr)(unsafe.Pointer(&struct{ uintptr }{(*WrenVM)(unsafe.Pointer(vm)).Fconfig.FreallocateFn})))(tls, memory, newSize, (*WrenVM)(unsafe.Pointer(vm)).Fconfig.FuserData)
}

// C documentation
//
//	// Captures the local variable [local] into an [Upvalue]. If that local is
//	// already in an upvalue, the existing one will be used. (This is important to
//	// ensure that multiple closures closing over the same variable actually see
//	// the same variable.) Otherwise, it will create a new open upvalue and add it
//	// the fiber's list of upvalues.
func captureUpvalue(tls *libc.TLS, vm uintptr, fiber uintptr, local uintptr) (r uintptr) {
	var createdUpvalue, prevUpvalue, upvalue uintptr
	_, _, _ = createdUpvalue, prevUpvalue, upvalue
	// If there are no open upvalues at all, we must need a new one.
	if (*ObjFiber)(unsafe.Pointer(fiber)).FopenUpvalues == libc.UintptrFromInt32(0) {
		(*ObjFiber)(unsafe.Pointer(fiber)).FopenUpvalues = XwrenNewUpvalue(tls, vm, local)
		return (*ObjFiber)(unsafe.Pointer(fiber)).FopenUpvalues
	}
	prevUpvalue = libc.UintptrFromInt32(0)
	upvalue = (*ObjFiber)(unsafe.Pointer(fiber)).FopenUpvalues
	// Walk towards the bottom of the stack until we find a previously existing
	// upvalue or pass where it should be.
	for upvalue != libc.UintptrFromInt32(0) && (*ObjUpvalue)(unsafe.Pointer(upvalue)).Fvalue > local {
		prevUpvalue = upvalue
		upvalue = (*ObjUpvalue)(unsafe.Pointer(upvalue)).Fnext
	}
	// Found an existing upvalue for this local.
	if upvalue != libc.UintptrFromInt32(0) && (*ObjUpvalue)(unsafe.Pointer(upvalue)).Fvalue == local {
		return upvalue
	}
	// We've walked past this local on the stack, so there must not be an
	// upvalue for it already. Make a new one and link it in in the right
	// place to keep the list sorted.
	createdUpvalue = XwrenNewUpvalue(tls, vm, local)
	if prevUpvalue == libc.UintptrFromInt32(0) {
		// The new one is the first one in the list.
		(*ObjFiber)(unsafe.Pointer(fiber)).FopenUpvalues = createdUpvalue
	} else {
		(*ObjUpvalue)(unsafe.Pointer(prevUpvalue)).Fnext = createdUpvalue
	}
	(*ObjUpvalue)(unsafe.Pointer(createdUpvalue)).Fnext = upvalue
	return createdUpvalue
}

// C documentation
//
//	// Closes any open upvalues that have been created for stack slots at [last]
//	// and above.
func closeUpvalues(tls *libc.TLS, fiber uintptr, last uintptr) {
	var upvalue uintptr
	_ = upvalue
	for (*ObjFiber)(unsafe.Pointer(fiber)).FopenUpvalues != libc.UintptrFromInt32(0) && (*ObjUpvalue)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FopenUpvalues)).Fvalue >= last {
		upvalue = (*ObjFiber)(unsafe.Pointer(fiber)).FopenUpvalues
		// Move the value into the upvalue itself and point the upvalue to it.
		(*ObjUpvalue)(unsafe.Pointer(upvalue)).Fclosed = *(*Value)(unsafe.Pointer((*ObjUpvalue)(unsafe.Pointer(upvalue)).Fvalue))
		(*ObjUpvalue)(unsafe.Pointer(upvalue)).Fvalue = upvalue + 32
		// Remove it from the open upvalue list.
		(*ObjFiber)(unsafe.Pointer(fiber)).FopenUpvalues = (*ObjUpvalue)(unsafe.Pointer(upvalue)).Fnext
	}
}

// C documentation
//
//	// Looks up a foreign method in [moduleName] on [className] with [signature].
//	//
//	// This will try the host's foreign method binder first. If that fails, it
//	// falls back to handling the built-in modules.
func findForeignMethod(tls *libc.TLS, vm uintptr, moduleName uintptr, className uintptr, isStatic uint8, signature uintptr) (r WrenForeignMethodFn) {
	var method WrenForeignMethodFn
	_ = method
	method = libc.UintptrFromInt32(0)
	if (*WrenVM)(unsafe.Pointer(vm)).Fconfig.FbindForeignMethodFn != libc.UintptrFromInt32(0) {
		method = (*(*func(*libc.TLS, uintptr, uintptr, uintptr, uint8, uintptr) WrenForeignMethodFn)(unsafe.Pointer(&struct{ uintptr }{(*WrenVM)(unsafe.Pointer(vm)).Fconfig.FbindForeignMethodFn})))(tls, vm, moduleName, className, isStatic, signature)
	}
	// If the host didn't provide it, see if it's an optional one.
	if method == libc.UintptrFromInt32(0) {
		if libc.Xstrcmp(tls, moduleName, __ccgo_ts+16261) == 0 {
			method = XwrenMetaBindForeignMethod(tls, vm, className, isStatic, signature)
		}
		if libc.Xstrcmp(tls, moduleName, __ccgo_ts+16266) == 0 {
			method = XwrenRandomBindForeignMethod(tls, vm, className, isStatic, signature)
		}
	}
	return method
}

// C documentation
//
//	// Defines [methodValue] as a method on [classObj].
//	//
//	// Handles both foreign methods where [methodValue] is a string containing the
//	// method's signature and Wren methods where [methodValue] is a function.
//	//
//	// Aborts the current fiber if the method is a foreign method that could not be
//	// found.
func bindMethod(tls *libc.TLS, vm uintptr, methodType int32, symbol int32, module uintptr, classObj uintptr, methodValue Value) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var className, name uintptr
	var _ /* method at bp+0 */ Method
	_, _ = className, name
	className = (*ObjClass)(unsafe.Pointer(classObj)).Fname + 32
	if methodType == int32(CODE_METHOD_STATIC) {
		classObj = (*ObjClass)(unsafe.Pointer(classObj)).Fobj.FclassObj
	}
	if wrenIsObjType6(tls, methodValue, int32(OBJ_STRING)) != 0 {
		name = uintptr(methodValue & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))) + 32
		(*(*Method)(unsafe.Pointer(bp))).Ftype1 = int32(METHOD_FOREIGN)
		*(*WrenForeignMethodFn)(unsafe.Pointer(bp + 8)) = findForeignMethod(tls, vm, (*ObjModule)(unsafe.Pointer(module)).Fname+32, className, libc.BoolUint8(methodType == int32(CODE_METHOD_STATIC)), name)
		if *(*WrenForeignMethodFn)(unsafe.Pointer(bp + 8)) == libc.UintptrFromInt32(0) {
			(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenStringFormat(tls, vm, __ccgo_ts+16273, libc.VaList(bp+24, methodValue, (*ObjClass)(unsafe.Pointer(classObj)).Fname+32, (*ObjModule)(unsafe.Pointer(module)).Fname+32))
			return
		}
	} else {
		*(*uintptr)(unsafe.Pointer(bp + 8)) = uintptr(methodValue & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
		(*(*Method)(unsafe.Pointer(bp))).Ftype1 = int32(METHOD_BLOCK)
		// Patch up the bytecode now that we know the superclass.
		XwrenBindMethodCode(tls, classObj, (*ObjClosure)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).Ffn)
	}
	XwrenBindMethod(tls, vm, classObj, symbol, *(*Method)(unsafe.Pointer(bp)))
}

func callForeign(tls *libc.TLS, vm uintptr, fiber uintptr, foreign WrenForeignMethodFn, numArgs int32) {
	(*WrenVM)(unsafe.Pointer(vm)).FapiStack = (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - uintptr(numArgs)*8
	(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{foreign})))(tls, vm)
	// Discard the stack slots for the arguments and temporaries but leave one
	// for the result.
	(*ObjFiber)(unsafe.Pointer(fiber)).FstackTop = (*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(1)*8
	(*WrenVM)(unsafe.Pointer(vm)).FapiStack = libc.UintptrFromInt32(0)
}

// C documentation
//
//	// Handles the current fiber having aborted because of an error.
//	//
//	// Walks the call chain of fibers, aborting each one until it hits a fiber that
//	// handles the error. If none do, tells the VM to stop.
func runtimeError(tls *libc.TLS, vm uintptr) {
	var caller, current uintptr
	var error1 Value
	_, _, _ = caller, current, error1
	current = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
	error1 = (*ObjFiber)(unsafe.Pointer(current)).Ferror1
	for current != libc.UintptrFromInt32(0) {
		// Every fiber along the call chain gets aborted with the same error.
		(*ObjFiber)(unsafe.Pointer(current)).Ferror1 = error1
		// If the caller ran this fiber using "try", give it the error and stop.
		if (*ObjFiber)(unsafe.Pointer(current)).Fstate == int32(FIBER_TRY) {
			// Make the caller's try method return the error message.
			*(*Value)(unsafe.Pointer((*sObjFiber)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(current)).Fcaller)).FstackTop + uintptr(-libc.Int32FromInt32(1))*8)) = (*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1
			(*WrenVM)(unsafe.Pointer(vm)).Ffiber = (*ObjFiber)(unsafe.Pointer(current)).Fcaller
			return
		}
		// Otherwise, unhook the caller since we will never resume and return to it.
		caller = (*ObjFiber)(unsafe.Pointer(current)).Fcaller
		(*ObjFiber)(unsafe.Pointer(current)).Fcaller = libc.UintptrFromInt32(0)
		current = caller
	}
	// If we got here, nothing caught the error, so show the stack trace.
	XwrenDebugPrintStackTrace(tls, vm)
	(*WrenVM)(unsafe.Pointer(vm)).Ffiber = libc.UintptrFromInt32(0)
	(*WrenVM)(unsafe.Pointer(vm)).FapiStack = libc.UintptrFromInt32(0)
}

// C documentation
//
//	// Aborts the current fiber with an appropriate method not found error for a
//	// method with [symbol] on [classObj].
func methodNotFound(tls *libc.TLS, vm uintptr, classObj uintptr, symbol int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenStringFormat(tls, vm, __ccgo_ts+16334, libc.VaList(bp+8, wrenObjectToValue6(tls, (*ObjClass)(unsafe.Pointer(classObj)).Fname), *(*uintptr)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FmethodNames.Fdata + uintptr(symbol)*8))+32))
}

// C documentation
//
//	// Looks up the previously loaded module with [name].
//	//
//	// Returns `NULL` if no module with that name has been loaded.
func getModule(tls *libc.TLS, vm uintptr, name Value) (r uintptr) {
	var moduleValue Value
	var v1 uintptr
	_, _ = moduleValue, v1
	moduleValue = XwrenMapGet(tls, (*WrenVM)(unsafe.Pointer(vm)).Fmodules, name)
	if !(moduleValue == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED))) {
		v1 = uintptr(moduleValue & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	} else {
		v1 = libc.UintptrFromInt32(0)
	}
	return v1
}

func compileInModule(tls *libc.TLS, vm uintptr, name Value, source uintptr, isExpression uint8, printErrors uint8) (r uintptr) {
	var closure, coreModule, fn, module uintptr
	var i int32
	_, _, _, _, _ = closure, coreModule, fn, i, module
	// See if the module has already been loaded.
	module = getModule(tls, vm, name)
	if module == libc.UintptrFromInt32(0) {
		module = XwrenNewModule(tls, vm, uintptr(name & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
		// It's possible for the wrenMapSet below to resize the modules map,
		// and trigger a GC while doing so. When this happens it will collect
		// the module we've just created. Once in the map it is safe.
		XwrenPushRoot(tls, vm, module)
		// Store it in the VM's module registry so we don't load the same module
		// multiple times.
		XwrenMapSet(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).Fmodules, name, wrenObjectToValue6(tls, module))
		XwrenPopRoot(tls, vm)
		// Implicitly import the core module.
		coreModule = getModule(tls, vm, libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)))
		i = 0
		for {
			if !(i < (*ObjModule)(unsafe.Pointer(coreModule)).Fvariables.Fcount) {
				break
			}
			XwrenDefineVariable(tls, vm, module, *(*uintptr)(unsafe.Pointer((*ObjModule)(unsafe.Pointer(coreModule)).FvariableNames.Fdata + uintptr(i)*8))+32, uint64((*ObjString)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*ObjModule)(unsafe.Pointer(coreModule)).FvariableNames.Fdata + uintptr(i)*8)))).Flength), *(*Value)(unsafe.Pointer((*ObjModule)(unsafe.Pointer(coreModule)).Fvariables.Fdata + uintptr(i)*8)), libc.UintptrFromInt32(0))
			goto _1
		_1:
			;
			i++
		}
	}
	fn = XwrenCompile(tls, vm, module, source, isExpression, printErrors)
	if fn == libc.UintptrFromInt32(0) {
		// TODO: Should we still store the module even if it didn't compile?
		return libc.UintptrFromInt32(0)
	}
	// Functions are always wrapped in closures.
	XwrenPushRoot(tls, vm, fn)
	closure = XwrenNewClosure(tls, vm, fn)
	XwrenPopRoot(tls, vm) // fn.
	return closure
}

// C documentation
//
//	// Verifies that [superclassValue] is a valid object to inherit from. That
//	// means it must be a class and cannot be the class of any built-in type.
//	//
//	// Also validates that it doesn't result in a class with too many fields and
//	// the other limitations foreign classes have.
//	//
//	// If successful, returns `null`. Otherwise, returns a string for the runtime
//	// error message.
func validateSuperclass(tls *libc.TLS, vm uintptr, name Value, superclassValue Value, numFields int32) (r Value) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var superclass uintptr
	_ = superclass
	// Make sure the superclass is a class.
	if !(wrenIsObjType6(tls, superclassValue, int32(OBJ_CLASS)) != 0) {
		return XwrenStringFormat(tls, vm, __ccgo_ts+16360, libc.VaList(bp+8, name))
	}
	// Make sure it doesn't inherit from a sealed built-in type. Primitive methods
	// on these classes assume the instance is one of the other Obj___ types and
	// will fail horribly if it's actually an ObjInstance.
	superclass = uintptr(superclassValue & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	if superclass == (*WrenVM)(unsafe.Pointer(vm)).FclassClass || superclass == (*WrenVM)(unsafe.Pointer(vm)).FfiberClass || superclass == (*WrenVM)(unsafe.Pointer(vm)).FfnClass || superclass == (*WrenVM)(unsafe.Pointer(vm)).FlistClass || superclass == (*WrenVM)(unsafe.Pointer(vm)).FmapClass || superclass == (*WrenVM)(unsafe.Pointer(vm)).FrangeClass || superclass == (*WrenVM)(unsafe.Pointer(vm)).FstringClass || superclass == (*WrenVM)(unsafe.Pointer(vm)).FboolClass || superclass == (*WrenVM)(unsafe.Pointer(vm)).FnullClass || superclass == (*WrenVM)(unsafe.Pointer(vm)).FnumClass {
		return XwrenStringFormat(tls, vm, __ccgo_ts+16410, libc.VaList(bp+8, name, wrenObjectToValue6(tls, (*ObjClass)(unsafe.Pointer(superclass)).Fname)))
	}
	if (*ObjClass)(unsafe.Pointer(superclass)).FnumFields == -int32(1) {
		return XwrenStringFormat(tls, vm, __ccgo_ts+16460, libc.VaList(bp+8, name, wrenObjectToValue6(tls, (*ObjClass)(unsafe.Pointer(superclass)).Fname)))
	}
	if numFields == -int32(1) && (*ObjClass)(unsafe.Pointer(superclass)).FnumFields > 0 {
		return XwrenStringFormat(tls, vm, __ccgo_ts+16509, libc.VaList(bp+8, name))
	}
	if (*ObjClass)(unsafe.Pointer(superclass)).FnumFields+numFields > int32(MAX_FIELDS) {
		return XwrenStringFormat(tls, vm, __ccgo_ts+16569, libc.VaList(bp+8, name))
	}
	return libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
}

func bindForeignClass(tls *libc.TLS, vm uintptr, classObj uintptr, module uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var methods WrenForeignClassMethods
	var symbol int32
	var _ /* method at bp+0 */ Method
	_, _ = methods, symbol
	methods.Fallocate = libc.UintptrFromInt32(0)
	methods.Ffinalize = libc.UintptrFromInt32(0)
	// Check the optional built-in module first so the host can override it.
	if (*WrenVM)(unsafe.Pointer(vm)).Fconfig.FbindForeignClassFn != libc.UintptrFromInt32(0) {
		methods = (*(*func(*libc.TLS, uintptr, uintptr, uintptr) WrenForeignClassMethods)(unsafe.Pointer(&struct{ uintptr }{(*WrenVM)(unsafe.Pointer(vm)).Fconfig.FbindForeignClassFn})))(tls, vm, (*ObjModule)(unsafe.Pointer(module)).Fname+32, (*ObjClass)(unsafe.Pointer(classObj)).Fname+32)
	}
	// If the host didn't provide it, see if it's a built in optional module.
	if methods.Fallocate == libc.UintptrFromInt32(0) && methods.Ffinalize == libc.UintptrFromInt32(0) {
		if libc.Xstrcmp(tls, (*ObjModule)(unsafe.Pointer(module)).Fname+32, __ccgo_ts+16266) == 0 {
			methods = XwrenRandomBindForeignClass(tls, vm, (*ObjModule)(unsafe.Pointer(module)).Fname+32, (*ObjClass)(unsafe.Pointer(classObj)).Fname+32)
		}
	}
	(*(*Method)(unsafe.Pointer(bp))).Ftype1 = int32(METHOD_FOREIGN)
	// Add the symbol even if there is no allocator so we can ensure that the
	// symbol itself is always in the symbol table.
	symbol = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+16640, uint64(10))
	if methods.Fallocate != libc.UintptrFromInt32(0) {
		*(*WrenForeignMethodFn)(unsafe.Pointer(bp + 8)) = methods.Fallocate
		XwrenBindMethod(tls, vm, classObj, symbol, *(*Method)(unsafe.Pointer(bp)))
	}
	// Add the symbol even if there is no finalizer so we can ensure that the
	// symbol itself is always in the symbol table.
	symbol = XwrenSymbolTableEnsure(tls, vm, vm+336, __ccgo_ts+16651, uint64(10))
	if methods.Ffinalize != libc.UintptrFromInt32(0) {
		*(*WrenForeignMethodFn)(unsafe.Pointer(bp + 8)) = methods.Ffinalize
		XwrenBindMethod(tls, vm, classObj, symbol, *(*Method)(unsafe.Pointer(bp)))
	}
}

// C documentation
//
//	// Completes the process for creating a new class.
//	//
//	// The class attributes instance and the class itself should be on the
//	// top of the fiber's stack.
//	//
//	// This process handles moving the attribute data for a class from
//	// compile time to runtime, since it now has all the attributes associated
//	// with a class, including for methods.
func endClass(tls *libc.TLS, vm uintptr) {
	var attributes, classValue Value
	var classObj uintptr
	_, _, _ = attributes, classObj, classValue
	// Pull the attributes and class off the stack
	attributes = *(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).FstackTop + uintptr(-libc.Int32FromInt32(2))*8))
	classValue = *(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).FstackTop + uintptr(-libc.Int32FromInt32(1))*8))
	// Remove the stack items
	*(*uintptr)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber + 32)) -= uintptr(2) * 8
	classObj = uintptr(classValue & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	(*ObjClass)(unsafe.Pointer(classObj)).Fattributes = attributes
}

// C documentation
//
//	// Creates a new class.
//	//
//	// If [numFields] is -1, the class is a foreign class. The name and superclass
//	// should be on top of the fiber's stack. After calling this, the top of the
//	// stack will contain the new class.
//	//
//	// Aborts the current fiber if an error occurs.
func createClass(tls *libc.TLS, vm uintptr, numFields int32, module uintptr) {
	var classObj uintptr
	var name, superclass Value
	_, _, _ = classObj, name, superclass
	// Pull the name and superclass off the stack.
	name = *(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).FstackTop + uintptr(-libc.Int32FromInt32(2))*8))
	superclass = *(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).FstackTop + uintptr(-libc.Int32FromInt32(1))*8))
	// We have two values on the stack and we are going to leave one, so discard
	// the other slot.
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).FstackTop -= 8
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = validateSuperclass(tls, vm, name, superclass, numFields)
	if wrenHasError6(tls, (*WrenVM)(unsafe.Pointer(vm)).Ffiber) != 0 {
		return
	}
	classObj = XwrenNewClass(tls, vm, uintptr(superclass & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))), numFields, uintptr(name & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	*(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).FstackTop + uintptr(-libc.Int32FromInt32(1))*8)) = wrenObjectToValue6(tls, classObj)
	if numFields == -int32(1) {
		bindForeignClass(tls, vm, classObj, module)
	}
}

func createForeign(tls *libc.TLS, vm uintptr, fiber uintptr, stack uintptr) {
	var classObj, method uintptr
	var symbol int32
	_, _, _ = classObj, method, symbol
	classObj = uintptr(*(*Value)(unsafe.Pointer(stack)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// TODO: Don't look up every time.
	symbol = XwrenSymbolTableFind(tls, vm+336, __ccgo_ts+16640, uint64(10))
	method = (*ObjClass)(unsafe.Pointer(classObj)).Fmethods.Fdata + uintptr(symbol)*16
	// Pass the constructor arguments to the allocator as well.
	(*WrenVM)(unsafe.Pointer(vm)).FapiStack = stack
	(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{*(*WrenForeignMethodFn)(unsafe.Pointer(&(*Method)(unsafe.Pointer(method)).Fas))})))(tls, vm)
	(*WrenVM)(unsafe.Pointer(vm)).FapiStack = libc.UintptrFromInt32(0)
}

func XwrenFinalizeForeign(tls *libc.TLS, vm uintptr, foreign uintptr) {
	var classObj, method uintptr
	var finalizer WrenFinalizerFn
	var symbol int32
	_, _, _, _ = classObj, finalizer, method, symbol
	// TODO: Don't look up every time.
	symbol = XwrenSymbolTableFind(tls, vm+336, __ccgo_ts+16651, uint64(10))
	// If there are no finalizers, don't finalize it.
	if symbol == -int32(1) {
		return
	}
	// If the class doesn't have a finalizer, bail out.
	classObj = (*ObjForeign)(unsafe.Pointer(foreign)).Fobj.FclassObj
	if symbol >= (*ObjClass)(unsafe.Pointer(classObj)).Fmethods.Fcount {
		return
	}
	method = (*ObjClass)(unsafe.Pointer(classObj)).Fmethods.Fdata + uintptr(symbol)*16
	if (*Method)(unsafe.Pointer(method)).Ftype1 == int32(METHOD_NONE) {
		return
	}
	finalizer = *(*WrenForeignMethodFn)(unsafe.Pointer(method + 8))
	(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{finalizer})))(tls, foreign+24)
}

// C documentation
//
//	// Let the host resolve an imported module name if it wants to.
func resolveModule(tls *libc.TLS, vm uintptr, name Value) (r Value) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var fiber, fn, importer, resolved uintptr
	_, _, _, _ = fiber, fn, importer, resolved
	// If the host doesn't care to resolve, leave the name alone.
	if (*WrenVM)(unsafe.Pointer(vm)).Fconfig.FresolveModuleFn == libc.UintptrFromInt32(0) {
		return name
	}
	fiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
	fn = (*ObjClosure)(unsafe.Pointer((*(*CallFrame)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24))).Fclosure)).Ffn
	importer = (*ObjModule)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fmodule)).Fname
	resolved = (*(*func(*libc.TLS, uintptr, uintptr, uintptr) uintptr)(unsafe.Pointer(&struct{ uintptr }{(*WrenVM)(unsafe.Pointer(vm)).Fconfig.FresolveModuleFn})))(tls, vm, importer+32, uintptr(name & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000)))+32)
	if resolved == libc.UintptrFromInt32(0) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenStringFormat(tls, vm, __ccgo_ts+16662, libc.VaList(bp+8, name, wrenObjectToValue6(tls, importer)))
		return libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	}
	// If they resolved to the exact same string, we don't need to copy it.
	if resolved == uintptr(name & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000)))+32 {
		return name
	}
	// Copy the string into a Wren String object.
	name = XwrenNewString(tls, vm, resolved)
	XwrenReallocate(tls, vm, resolved, uint64(0), uint64(0))
	return name
}

func importModule(tls *libc.TLS, vm uintptr, name Value) (r Value) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var existing Value
	var moduleClosure, nameString, source uintptr
	var result WrenLoadModuleResult
	_, _, _, _, _ = existing, moduleClosure, nameString, result, source
	name = resolveModule(tls, vm, name)
	if name == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) {
		return libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	}
	// If the module is already loaded, we don't need to do anything.
	existing = XwrenMapGet(tls, (*WrenVM)(unsafe.Pointer(vm)).Fmodules, name)
	if !(existing == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED))) {
		return existing
	}
	XwrenPushRoot(tls, vm, uintptr(name & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	result = WrenLoadModuleResult{}
	source = libc.UintptrFromInt32(0)
	// Let the host try to provide the module.
	if (*WrenVM)(unsafe.Pointer(vm)).Fconfig.FloadModuleFn != libc.UintptrFromInt32(0) {
		result = (*(*func(*libc.TLS, uintptr, uintptr) WrenLoadModuleResult)(unsafe.Pointer(&struct{ uintptr }{(*WrenVM)(unsafe.Pointer(vm)).Fconfig.FloadModuleFn})))(tls, vm, uintptr(name & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000)))+32)
	}
	// If the host didn't provide it, see if it's a built in optional module.
	if result.Fsource == libc.UintptrFromInt32(0) {
		result.FonComplete = libc.UintptrFromInt32(0)
		nameString = uintptr(name & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
		if libc.Xstrcmp(tls, nameString+32, __ccgo_ts+16261) == 0 {
			result.Fsource = XwrenMetaSource(tls)
		}
		if libc.Xstrcmp(tls, nameString+32, __ccgo_ts+16266) == 0 {
			result.Fsource = XwrenRandomSource(tls)
		}
	}
	if result.Fsource == libc.UintptrFromInt32(0) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenStringFormat(tls, vm, __ccgo_ts+16710, libc.VaList(bp+8, name))
		XwrenPopRoot(tls, vm) // name.
		return libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	}
	moduleClosure = compileInModule(tls, vm, name, result.Fsource, uint8(false1), uint8(true1))
	// Now that we're done, give the result back in case there's cleanup to do.
	if result.FonComplete != 0 {
		(*(*func(*libc.TLS, uintptr, uintptr, WrenLoadModuleResult1))(unsafe.Pointer(&struct{ uintptr }{result.FonComplete})))(tls, vm, uintptr(name & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000)))+32, result)
	}
	if moduleClosure == libc.UintptrFromInt32(0) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenStringFormat(tls, vm, __ccgo_ts+16737, libc.VaList(bp+8, name))
		XwrenPopRoot(tls, vm) // name.
		return libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	}
	XwrenPopRoot(tls, vm) // name.
	// Return the closure that executes the module.
	return wrenObjectToValue6(tls, moduleClosure)
}

func getModuleVariable(tls *libc.TLS, vm uintptr, module uintptr, variableName Value) (r Value) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var variable uintptr
	var variableEntry uint32_t
	_, _ = variable, variableEntry
	variable = uintptr(variableName & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	variableEntry = libc.Uint32FromInt32(XwrenSymbolTableFind(tls, module+40, variable+32, uint64((*ObjString)(unsafe.Pointer(variable)).Flength)))
	// It's a runtime error if the imported variable does not exist.
	if variableEntry != uint32(0xffffffff) {
		return *(*Value)(unsafe.Pointer((*ObjModule)(unsafe.Pointer(module)).Fvariables.Fdata + uintptr(variableEntry)*8))
	}
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenStringFormat(tls, vm, __ccgo_ts+16767, libc.VaList(bp+8, variableName, wrenObjectToValue6(tls, (*ObjModule)(unsafe.Pointer(module)).Fname)))
	return libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
}

func checkArity(tls *libc.TLS, vm uintptr, value Value, numArgs int32) (r uint8) {
	var fn uintptr
	_ = fn
	fn = (*ObjClosure)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).Ffn
	// We only care about missing arguments, not extras. The "- 1" is because
	// numArgs includes the receiver, the function itself, which we don't want to
	// count.
	if numArgs-int32(1) >= (*ObjFn)(unsafe.Pointer(fn)).Farity {
		return uint8(true1)
	}
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenNewStringLength(tls, vm, __ccgo_ts+16818, libc.Uint64FromInt64(33)-libc.Uint64FromInt32(1))
	return uint8(false1)
}

// C documentation
//
//	// The main bytecode interpreter loop. This is where the magic happens. It is
//	// also, as you can imagine, highly performance critical.
func runInterpreter(tls *libc.TLS, vm uintptr, fiber uintptr) (r WrenInterpretResult) {
	var args, classObj, classObj1, closure, closure1, fn, frame, function, instance, instance1, instance2, instance3, ip, method, resumingFiber, stackStart, upvalues, upvalues1, v100, v101, v102, v103, v104, v105, v106, v107, v108, v109, v110, v111, v112, v113, v114, v115, v116, v117, v118, v119, v120, v122, v123, v124, v125, v126, v127, v128, v129, v130, v2, v81, v82, v83, v84, v85, v86, v87, v88, v89, v90, v91, v92, v93, v94, v95, v96, v97, v98 uintptr
	var condition, condition1, condition2, method1, receiver, receiver1, receiver2, receiver3, result, result1, variable Value
	var field, field1, field2, field3, index, isLocal uint8_t
	var i, numArgs, symbol int32
	var instruction, v1 Code
	var offset, offset1, offset2, offset3, offset4, symbol1 uint16_t
	var v99 bool
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = args, classObj, classObj1, closure, closure1, condition, condition1, condition2, field, field1, field2, field3, fn, frame, function, i, index, instance, instance1, instance2, instance3, instruction, ip, isLocal, method, method1, numArgs, offset, offset1, offset2, offset3, offset4, receiver, receiver1, receiver2, receiver3, result, result1, resumingFiber, stackStart, symbol, symbol1, upvalues, upvalues1, variable, v1, v100, v101, v102, v103, v104, v105, v106, v107, v108, v109, v110, v111, v112, v113, v114, v115, v116, v117, v118, v119, v120, v122, v123, v124, v125, v126, v127, v128, v129, v130, v2, v81, v82, v83, v84, v85, v86, v87, v88, v89, v90, v91, v92, v93, v94, v95, v96, v97, v98, v99
	// Remember the current fiber so we can find it if a GC happens.
	(*WrenVM)(unsafe.Pointer(vm)).Ffiber = fiber
	(*ObjFiber)(unsafe.Pointer(fiber)).Fstate = int32(FIBER_ROOT)
	// These macros are designed to only be invoked within this function.
	// Use this before a CallFrame is pushed to store the local variables back
	// into the current one.
	// Use this after a CallFrame has been pushed or popped to refresh the local
	// variables.
	// Terminates the current fiber with error string [error]. If another calling
	// fiber is willing to catch the error, transfers control to it, otherwise
	// exits the interpreter.
	frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
	stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
	ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
	fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
	goto loop
loop:
	;
	v2 = ip
	ip++
	v1 = libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(v2)))
	instruction = v1
	switch v1 {
	case int32(CODE_LOAD_LOCAL_8):
		goto _3
	case int32(CODE_LOAD_LOCAL_7):
		goto _4
	case int32(CODE_LOAD_LOCAL_6):
		goto _5
	case int32(CODE_LOAD_LOCAL_5):
		goto _6
	case int32(CODE_LOAD_LOCAL_4):
		goto _7
	case int32(CODE_LOAD_LOCAL_3):
		goto _8
	case int32(CODE_LOAD_LOCAL_2):
		goto _9
	case int32(CODE_LOAD_LOCAL_1):
		goto _10
	case int32(CODE_LOAD_LOCAL_0):
		goto _11
	case int32(CODE_LOAD_LOCAL):
		goto _12
	case int32(CODE_LOAD_FIELD_THIS):
		goto _13
	case int32(CODE_POP):
		goto _14
	case int32(CODE_NULL):
		goto _15
	case int32(CODE_FALSE):
		goto _16
	case int32(CODE_TRUE):
		goto _17
	case int32(CODE_STORE_LOCAL):
		goto _18
	case int32(CODE_CONSTANT):
		goto _19
	case int32(CODE_CALL_16):
		goto _20
	case int32(CODE_CALL_15):
		goto _21
	case int32(CODE_CALL_14):
		goto _22
	case int32(CODE_CALL_13):
		goto _23
	case int32(CODE_CALL_12):
		goto _24
	case int32(CODE_CALL_11):
		goto _25
	case int32(CODE_CALL_10):
		goto _26
	case int32(CODE_CALL_9):
		goto _27
	case int32(CODE_CALL_8):
		goto _28
	case int32(CODE_CALL_7):
		goto _29
	case int32(CODE_CALL_6):
		goto _30
	case int32(CODE_CALL_5):
		goto _31
	case int32(CODE_CALL_4):
		goto _32
	case int32(CODE_CALL_3):
		goto _33
	case int32(CODE_CALL_2):
		goto _34
	case int32(CODE_CALL_1):
		goto _35
	case int32(CODE_CALL_0):
		goto _36
	case int32(CODE_SUPER_16):
		goto _37
	case int32(CODE_SUPER_15):
		goto _38
	case int32(CODE_SUPER_14):
		goto _39
	case int32(CODE_SUPER_13):
		goto _40
	case int32(CODE_SUPER_12):
		goto _41
	case int32(CODE_SUPER_11):
		goto _42
	case int32(CODE_SUPER_10):
		goto _43
	case int32(CODE_SUPER_9):
		goto _44
	case int32(CODE_SUPER_8):
		goto _45
	case int32(CODE_SUPER_7):
		goto _46
	case int32(CODE_SUPER_6):
		goto _47
	case int32(CODE_SUPER_5):
		goto _48
	case int32(CODE_SUPER_4):
		goto _49
	case int32(CODE_SUPER_3):
		goto _50
	case int32(CODE_SUPER_2):
		goto _51
	case int32(CODE_SUPER_1):
		goto _52
	case int32(CODE_SUPER_0):
		goto _53
	case int32(CODE_LOAD_UPVALUE):
		goto _54
	case int32(CODE_STORE_UPVALUE):
		goto _55
	case int32(CODE_LOAD_MODULE_VAR):
		goto _56
	case int32(CODE_STORE_MODULE_VAR):
		goto _57
	case int32(CODE_STORE_FIELD_THIS):
		goto _58
	case int32(CODE_LOAD_FIELD):
		goto _59
	case int32(CODE_STORE_FIELD):
		goto _60
	case int32(CODE_JUMP):
		goto _61
	case int32(CODE_LOOP):
		goto _62
	case int32(CODE_JUMP_IF):
		goto _63
	case int32(CODE_AND):
		goto _64
	case int32(CODE_OR):
		goto _65
	case int32(CODE_CLOSE_UPVALUE):
		goto _66
	case int32(CODE_RETURN):
		goto _67
	case int32(CODE_CONSTRUCT):
		goto _68
	case int32(CODE_FOREIGN_CONSTRUCT):
		goto _69
	case int32(CODE_CLOSURE):
		goto _70
	case int32(CODE_END_CLASS):
		goto _71
	case int32(CODE_CLASS):
		goto _72
	case int32(CODE_FOREIGN_CLASS):
		goto _73
	case int32(CODE_METHOD_STATIC):
		goto _74
	case int32(CODE_METHOD_INSTANCE):
		goto _75
	case int32(CODE_END_MODULE):
		goto _76
	case int32(CODE_IMPORT_MODULE):
		goto _77
	case int32(CODE_IMPORT_VARIABLE):
		goto _78
	case int32(CODE_END):
		goto _79
	}
	goto _80
_11:
	;
_10:
	;
_9:
	;
_8:
	;
_7:
	;
_6:
	;
_5:
	;
_4:
	;
_3:
	;
	v82 = fiber + 32
	v81 = *(*uintptr)(unsafe.Pointer(v82))
	*(*uintptr)(unsafe.Pointer(v82)) += 8
	*(*Value)(unsafe.Pointer(v81)) = *(*Value)(unsafe.Pointer(stackStart + uintptr(instruction-int32(CODE_LOAD_LOCAL_0))*8))
	goto loop
_12:
	;
	v84 = fiber + 32
	v83 = *(*uintptr)(unsafe.Pointer(v84))
	*(*uintptr)(unsafe.Pointer(v84)) += 8
	v85 = ip
	ip++
	*(*Value)(unsafe.Pointer(v83)) = *(*Value)(unsafe.Pointer(stackStart + uintptr(*(*uint8_t)(unsafe.Pointer(v85)))*8))
	goto loop
_13:
	;
	v86 = ip
	ip++
	field = *(*uint8_t)(unsafe.Pointer(v86))
	receiver = *(*Value)(unsafe.Pointer(stackStart))
	instance = uintptr(receiver & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	v88 = fiber + 32
	v87 = *(*uintptr)(unsafe.Pointer(v88))
	*(*uintptr)(unsafe.Pointer(v88)) += 8
	*(*Value)(unsafe.Pointer(v87)) = *(*Value)(unsafe.Pointer(instance + 24 + uintptr(field)*8))
	goto loop
_14:
	;
	(*ObjFiber)(unsafe.Pointer(fiber)).FstackTop -= 8
	goto loop
_15:
	;
	v90 = fiber + 32
	v89 = *(*uintptr)(unsafe.Pointer(v90))
	*(*uintptr)(unsafe.Pointer(v90)) += 8
	*(*Value)(unsafe.Pointer(v89)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	goto loop
_16:
	;
	v92 = fiber + 32
	v91 = *(*uintptr)(unsafe.Pointer(v92))
	*(*uintptr)(unsafe.Pointer(v92)) += 8
	*(*Value)(unsafe.Pointer(v91)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	goto loop
_17:
	;
	v94 = fiber + 32
	v93 = *(*uintptr)(unsafe.Pointer(v94))
	*(*uintptr)(unsafe.Pointer(v94)) += 8
	*(*Value)(unsafe.Pointer(v93)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	goto loop
_18:
	;
	v95 = ip
	ip++
	*(*Value)(unsafe.Pointer(stackStart + uintptr(*(*uint8_t)(unsafe.Pointer(v95)))*8)) = *(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - libc.UintptrFromInt32(1)*8))
	goto loop
_19:
	;
	v97 = fiber + 32
	v96 = *(*uintptr)(unsafe.Pointer(v97))
	*(*uintptr)(unsafe.Pointer(v97)) += 8
	ip += uintptr(2)
	*(*Value)(unsafe.Pointer(v96)) = *(*Value)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fconstants.Fdata + uintptr(libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8)|libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1)))))))*8))
	goto loop
_36:
	;
_35:
	;
_34:
	;
_33:
	;
_32:
	;
_31:
	;
_30:
	;
_29:
	;
_28:
	;
_27:
	;
_26:
	;
_25:
	;
_24:
	;
_23:
	;
_22:
	;
_21:
	;
_20:
	;
	// Add one for the implicit receiver argument.
	numArgs = instruction - int32(CODE_CALL_0) + int32(1)
	ip += uintptr(2)
	symbol = libc.Int32FromUint16(libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1)))))))
	// The receiver is the first argument.
	args = (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - uintptr(numArgs)*8
	classObj = wrenGetClassInline6(tls, vm, *(*Value)(unsafe.Pointer(args)))
	goto completeCall
_53:
	;
_52:
	;
_51:
	;
_50:
	;
_49:
	;
_48:
	;
_47:
	;
_46:
	;
_45:
	;
_44:
	;
_43:
	;
_42:
	;
_41:
	;
_40:
	;
_39:
	;
_38:
	;
_37:
	;
	// Add one for the implicit receiver argument.
	numArgs = instruction - int32(CODE_SUPER_0) + int32(1)
	ip += uintptr(2)
	symbol = libc.Int32FromUint16(libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1)))))))
	// The receiver is the first argument.
	args = (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - uintptr(numArgs)*8
	// The superclass is stored in a constant.
	ip += uintptr(2)
	classObj = uintptr(*(*Value)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fconstants.Fdata + uintptr(libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8)|libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1)))))))*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	goto completeCall
	goto completeCall
completeCall:
	;
	// If the class's method table doesn't include the symbol, bail.
	if v99 = symbol >= (*ObjClass)(unsafe.Pointer(classObj)).Fmethods.Fcount; !v99 {
		v98 = (*ObjClass)(unsafe.Pointer(classObj)).Fmethods.Fdata + uintptr(symbol)*16
		method = v98
	}
	if v99 || (*Method)(unsafe.Pointer(v98)).Ftype1 == int32(METHOD_NONE) {
		methodNotFound(tls, vm, classObj, symbol)
		(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
		runtimeError(tls, vm)
		if (*WrenVM)(unsafe.Pointer(vm)).Ffiber == libc.UintptrFromInt32(0) {
			return int32(WREN_RESULT_RUNTIME_ERROR)
		}
		fiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
		frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
		stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
		ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
		fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
		goto loop
	}
	switch (*Method)(unsafe.Pointer(method)).Ftype1 {
	case int32(METHOD_PRIMITIVE):
		if (*(*func(*libc.TLS, uintptr, uintptr) uint8)(unsafe.Pointer(&struct{ uintptr }{(*Method)(unsafe.Pointer(method)).Fas.Fprimitive})))(tls, vm, args) != 0 {
			// The result is now in the first arg slot. Discard the other
			// stack slots.
			*(*uintptr)(unsafe.Pointer(fiber + 32)) -= uintptr(numArgs-int32(1)) * 8
		} else {
			// An error, fiber switch, or call frame change occurred.
			(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
			// If we don't have a fiber to switch to, stop interpreting.
			fiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
			if fiber == libc.UintptrFromInt32(0) {
				return int32(WREN_RESULT_SUCCESS)
			}
			if wrenHasError6(tls, fiber) != 0 {
				(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
				runtimeError(tls, vm)
				if (*WrenVM)(unsafe.Pointer(vm)).Ffiber == libc.UintptrFromInt32(0) {
					return int32(WREN_RESULT_RUNTIME_ERROR)
				}
				fiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
				frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
				stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
				ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
				fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
				goto loop
			}
			frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
			stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
			ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
			fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
		}
	case int32(METHOD_FUNCTION_CALL):
		if !(checkArity(tls, vm, *(*Value)(unsafe.Pointer(args)), numArgs) != 0) {
			(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
			runtimeError(tls, vm)
			if (*WrenVM)(unsafe.Pointer(vm)).Ffiber == libc.UintptrFromInt32(0) {
				return int32(WREN_RESULT_RUNTIME_ERROR)
			}
			fiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
			frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
			stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
			ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
			fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
			goto loop
			break
		}
		(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
		(*(*func(*libc.TLS, uintptr, uintptr) uint8)(unsafe.Pointer(&struct{ uintptr }{(*Method)(unsafe.Pointer(method)).Fas.Fprimitive})))(tls, vm, args)
		frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
		stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
		ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
		fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
	case int32(METHOD_FOREIGN):
		callForeign(tls, vm, fiber, *(*WrenForeignMethodFn)(unsafe.Pointer(method + 8)), numArgs)
		if wrenHasError6(tls, fiber) != 0 {
			(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
			runtimeError(tls, vm)
			if (*WrenVM)(unsafe.Pointer(vm)).Ffiber == libc.UintptrFromInt32(0) {
				return int32(WREN_RESULT_RUNTIME_ERROR)
			}
			fiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
			frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
			stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
			ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
			fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
			goto loop
		}
	case int32(METHOD_BLOCK):
		(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
		wrenCallFunction6(tls, vm, fiber, *(*uintptr)(unsafe.Pointer(method + 8)), numArgs)
		frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
		stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
		ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
		fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
	case int32(METHOD_NONE):
		libc.X__builtin_unreachable(tls)
		break
	}
	goto loop
_54:
	;
	upvalues = (*CallFrame)(unsafe.Pointer(frame)).Fclosure + 32
	v101 = fiber + 32
	v100 = *(*uintptr)(unsafe.Pointer(v101))
	*(*uintptr)(unsafe.Pointer(v101)) += 8
	v102 = ip
	ip++
	*(*Value)(unsafe.Pointer(v100)) = *(*Value)(unsafe.Pointer((*ObjUpvalue)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(upvalues + uintptr(*(*uint8_t)(unsafe.Pointer(v102)))*8)))).Fvalue))
	goto loop
_55:
	;
	upvalues1 = (*CallFrame)(unsafe.Pointer(frame)).Fclosure + 32
	v103 = ip
	ip++
	*(*Value)(unsafe.Pointer((*ObjUpvalue)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(upvalues1 + uintptr(*(*uint8_t)(unsafe.Pointer(v103)))*8)))).Fvalue)) = *(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - libc.UintptrFromInt32(1)*8))
	goto loop
_56:
	;
	v105 = fiber + 32
	v104 = *(*uintptr)(unsafe.Pointer(v105))
	*(*uintptr)(unsafe.Pointer(v105)) += 8
	ip += uintptr(2)
	*(*Value)(unsafe.Pointer(v104)) = *(*Value)(unsafe.Pointer((*ObjModule)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fmodule)).Fvariables.Fdata + uintptr(libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8)|libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1)))))))*8))
	goto loop
_57:
	;
	ip += uintptr(2)
	*(*Value)(unsafe.Pointer((*ObjModule)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fmodule)).Fvariables.Fdata + uintptr(libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8)|libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1)))))))*8)) = *(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - libc.UintptrFromInt32(1)*8))
	goto loop
_58:
	;
	v106 = ip
	ip++
	field1 = *(*uint8_t)(unsafe.Pointer(v106))
	receiver1 = *(*Value)(unsafe.Pointer(stackStart))
	instance1 = uintptr(receiver1 & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	*(*Value)(unsafe.Pointer(instance1 + 24 + uintptr(field1)*8)) = *(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - libc.UintptrFromInt32(1)*8))
	goto loop
_59:
	;
	v107 = ip
	ip++
	field2 = *(*uint8_t)(unsafe.Pointer(v107))
	v109 = fiber + 32
	*(*uintptr)(unsafe.Pointer(v109)) -= 8
	v108 = *(*uintptr)(unsafe.Pointer(v109))
	receiver2 = *(*Value)(unsafe.Pointer(v108))
	instance2 = uintptr(receiver2 & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	v111 = fiber + 32
	v110 = *(*uintptr)(unsafe.Pointer(v111))
	*(*uintptr)(unsafe.Pointer(v111)) += 8
	*(*Value)(unsafe.Pointer(v110)) = *(*Value)(unsafe.Pointer(instance2 + 24 + uintptr(field2)*8))
	goto loop
_60:
	;
	v112 = ip
	ip++
	field3 = *(*uint8_t)(unsafe.Pointer(v112))
	v114 = fiber + 32
	*(*uintptr)(unsafe.Pointer(v114)) -= 8
	v113 = *(*uintptr)(unsafe.Pointer(v114))
	receiver3 = *(*Value)(unsafe.Pointer(v113))
	instance3 = uintptr(receiver3 & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	*(*Value)(unsafe.Pointer(instance3 + 24 + uintptr(field3)*8)) = *(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - libc.UintptrFromInt32(1)*8))
	goto loop
_61:
	;
	ip += uintptr(2)
	offset = libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1))))))
	ip += uintptr(offset)
	goto loop
_62:
	;
	ip += uintptr(2)
	// Jump back to the top of the loop.
	offset1 = libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1))))))
	ip -= uintptr(offset1)
	goto loop
_63:
	;
	ip += uintptr(2)
	offset2 = libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1))))))
	v116 = fiber + 32
	*(*uintptr)(unsafe.Pointer(v116)) -= 8
	v115 = *(*uintptr)(unsafe.Pointer(v116))
	condition = *(*Value)(unsafe.Pointer(v115))
	if wrenIsFalsyValue6(tls, condition) != 0 {
		ip += uintptr(offset2)
	}
	goto loop
_64:
	;
	ip += uintptr(2)
	offset3 = libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1))))))
	condition1 = *(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - libc.UintptrFromInt32(1)*8))
	if wrenIsFalsyValue6(tls, condition1) != 0 {
		// Short-circuit the right hand side.
		ip += uintptr(offset3)
	} else {
		// Discard the condition and evaluate the right hand side.
		(*ObjFiber)(unsafe.Pointer(fiber)).FstackTop -= 8
	}
	goto loop
_65:
	;
	ip += uintptr(2)
	offset4 = libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1))))))
	condition2 = *(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - libc.UintptrFromInt32(1)*8))
	if wrenIsFalsyValue6(tls, condition2) != 0 {
		// Discard the condition and evaluate the right hand side.
		(*ObjFiber)(unsafe.Pointer(fiber)).FstackTop -= 8
	} else {
		// Short-circuit the right hand side.
		ip += uintptr(offset4)
	}
	goto loop
_66:
	;
	// Close the upvalue for the local if we have one.
	closeUpvalues(tls, fiber, (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop-uintptr(1)*8)
	(*ObjFiber)(unsafe.Pointer(fiber)).FstackTop -= 8
	goto loop
_67:
	;
	v118 = fiber + 32
	*(*uintptr)(unsafe.Pointer(v118)) -= 8
	v117 = *(*uintptr)(unsafe.Pointer(v118))
	result = *(*Value)(unsafe.Pointer(v117))
	(*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames--
	// Close any upvalues still in scope.
	closeUpvalues(tls, fiber, stackStart)
	// If the fiber is complete, end it.
	if (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames == 0 {
		// See if there's another fiber to return to. If not, we're done.
		if (*ObjFiber)(unsafe.Pointer(fiber)).Fcaller == libc.UintptrFromInt32(0) {
			// Store the final result value at the beginning of the stack so the
			// C API can get it.
			*(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).Fstack)) = result
			(*ObjFiber)(unsafe.Pointer(fiber)).FstackTop = (*ObjFiber)(unsafe.Pointer(fiber)).Fstack + uintptr(1)*8
			return int32(WREN_RESULT_SUCCESS)
		}
		resumingFiber = (*ObjFiber)(unsafe.Pointer(fiber)).Fcaller
		(*ObjFiber)(unsafe.Pointer(fiber)).Fcaller = libc.UintptrFromInt32(0)
		fiber = resumingFiber
		(*WrenVM)(unsafe.Pointer(vm)).Ffiber = resumingFiber
		// Store the result in the resuming fiber.
		*(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop + uintptr(-libc.Int32FromInt32(1))*8)) = result
	} else {
		// Store the result of the block in the first slot, which is where the
		// caller expects it.
		*(*Value)(unsafe.Pointer(stackStart)) = result
		// Discard the stack slots for the call frame (leaving one slot for the
		// result).
		(*ObjFiber)(unsafe.Pointer(fiber)).FstackTop = (*CallFrame)(unsafe.Pointer(frame)).FstackStart + uintptr(1)*8
	}
	frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
	stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
	ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
	fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
	goto loop
_68:
	;
	*(*Value)(unsafe.Pointer(stackStart)) = XwrenNewInstance(tls, vm, uintptr(*(*Value)(unsafe.Pointer(stackStart)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	goto loop
_69:
	;
	createForeign(tls, vm, fiber, stackStart)
	if wrenHasError6(tls, fiber) != 0 {
		(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
		runtimeError(tls, vm)
		if (*WrenVM)(unsafe.Pointer(vm)).Ffiber == libc.UintptrFromInt32(0) {
			return int32(WREN_RESULT_RUNTIME_ERROR)
		}
		fiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
		frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
		stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
		ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
		fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
		goto loop
	}
	goto loop
_70:
	;
	ip += uintptr(2)
	// Create the closure and push it on the stack before creating upvalues
	// so that it doesn't get collected.
	function = uintptr(*(*Value)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fconstants.Fdata + uintptr(libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8)|libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1)))))))*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	closure = XwrenNewClosure(tls, vm, function)
	v120 = fiber + 32
	v119 = *(*uintptr)(unsafe.Pointer(v120))
	*(*uintptr)(unsafe.Pointer(v120)) += 8
	*(*Value)(unsafe.Pointer(v119)) = wrenObjectToValue6(tls, closure)
	// Capture upvalues, if any.
	i = 0
	for {
		if !(i < (*ObjFn)(unsafe.Pointer(function)).FnumUpvalues) {
			break
		}
		v122 = ip
		ip++
		isLocal = *(*uint8_t)(unsafe.Pointer(v122))
		v123 = ip
		ip++
		index = *(*uint8_t)(unsafe.Pointer(v123))
		if isLocal != 0 {
			// Make an new upvalue to close over the parent's local variable.
			*(*uintptr)(unsafe.Pointer(closure + 32 + uintptr(i)*8)) = captureUpvalue(tls, vm, fiber, (*CallFrame)(unsafe.Pointer(frame)).FstackStart+uintptr(index)*8)
		} else {
			// Use the same upvalue as the current call frame.
			*(*uintptr)(unsafe.Pointer(closure + 32 + uintptr(i)*8)) = *(*uintptr)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure + 32 + uintptr(index)*8))
		}
		goto _121
	_121:
		;
		i++
	}
	goto loop
_71:
	;
	endClass(tls, vm)
	if wrenHasError6(tls, fiber) != 0 {
		(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
		runtimeError(tls, vm)
		if (*WrenVM)(unsafe.Pointer(vm)).Ffiber == libc.UintptrFromInt32(0) {
			return int32(WREN_RESULT_RUNTIME_ERROR)
		}
		fiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
		frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
		stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
		ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
		fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
		goto loop
	}
	goto loop
_72:
	;
	v124 = ip
	ip++
	createClass(tls, vm, libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(v124))), libc.UintptrFromInt32(0))
	if wrenHasError6(tls, fiber) != 0 {
		(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
		runtimeError(tls, vm)
		if (*WrenVM)(unsafe.Pointer(vm)).Ffiber == libc.UintptrFromInt32(0) {
			return int32(WREN_RESULT_RUNTIME_ERROR)
		}
		fiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
		frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
		stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
		ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
		fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
		goto loop
	}
	goto loop
_73:
	;
	createClass(tls, vm, -int32(1), (*ObjFn)(unsafe.Pointer(fn)).Fmodule)
	if wrenHasError6(tls, fiber) != 0 {
		(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
		runtimeError(tls, vm)
		if (*WrenVM)(unsafe.Pointer(vm)).Ffiber == libc.UintptrFromInt32(0) {
			return int32(WREN_RESULT_RUNTIME_ERROR)
		}
		fiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
		frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
		stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
		ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
		fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
		goto loop
	}
	goto loop
_75:
	;
_74:
	;
	ip += uintptr(2)
	symbol1 = libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1))))))
	classObj1 = uintptr(*(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - libc.UintptrFromInt32(1)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	method1 = *(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - libc.UintptrFromInt32(2)*8))
	bindMethod(tls, vm, instruction, libc.Int32FromUint16(symbol1), (*ObjFn)(unsafe.Pointer(fn)).Fmodule, classObj1, method1)
	if wrenHasError6(tls, fiber) != 0 {
		(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
		runtimeError(tls, vm)
		if (*WrenVM)(unsafe.Pointer(vm)).Ffiber == libc.UintptrFromInt32(0) {
			return int32(WREN_RESULT_RUNTIME_ERROR)
		}
		fiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
		frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
		stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
		ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
		fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
		goto loop
	}
	(*ObjFiber)(unsafe.Pointer(fiber)).FstackTop -= 8
	(*ObjFiber)(unsafe.Pointer(fiber)).FstackTop -= 8
	goto loop
_76:
	;
	(*WrenVM)(unsafe.Pointer(vm)).FlastModule = (*ObjFn)(unsafe.Pointer(fn)).Fmodule
	v126 = fiber + 32
	v125 = *(*uintptr)(unsafe.Pointer(v126))
	*(*uintptr)(unsafe.Pointer(v126)) += 8
	*(*Value)(unsafe.Pointer(v125)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	goto loop
_77:
	;
	// Make a slot on the stack for the module's fiber to place the return
	// value. It will be popped after this fiber is resumed. Store the
	// imported module's closure in the slot in case a GC happens when
	// invoking the closure.
	v128 = fiber + 32
	v127 = *(*uintptr)(unsafe.Pointer(v128))
	*(*uintptr)(unsafe.Pointer(v128)) += 8
	ip += uintptr(2)
	*(*Value)(unsafe.Pointer(v127)) = importModule(tls, vm, *(*Value)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fconstants.Fdata + uintptr(libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8)|libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1)))))))*8)))
	if wrenHasError6(tls, fiber) != 0 {
		(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
		runtimeError(tls, vm)
		if (*WrenVM)(unsafe.Pointer(vm)).Ffiber == libc.UintptrFromInt32(0) {
			return int32(WREN_RESULT_RUNTIME_ERROR)
		}
		fiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
		frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
		stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
		ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
		fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
		goto loop
	}
	// If we get a closure, call it to execute the module body.
	if wrenIsObjType6(tls, *(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - libc.UintptrFromInt32(1)*8)), int32(OBJ_CLOSURE)) != 0 {
		(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
		closure1 = uintptr(*(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - libc.UintptrFromInt32(1)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
		wrenCallFunction6(tls, vm, fiber, closure1, int32(1))
		frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
		stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
		ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
		fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
	} else {
		// The module has already been loaded. Remember it so we can import
		// variables from it if needed.
		(*WrenVM)(unsafe.Pointer(vm)).FlastModule = uintptr(*(*Value)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop - libc.UintptrFromInt32(1)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	}
	goto loop
_78:
	;
	ip += uintptr(2)
	variable = *(*Value)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fconstants.Fdata + uintptr(libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(2)))))<<libc.Int32FromInt32(8)|libc.Int32FromUint8(*(*uint8_t)(unsafe.Pointer(ip + uintptr(-libc.Int32FromInt32(1)))))))*8))
	result1 = getModuleVariable(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).FlastModule, variable)
	if wrenHasError6(tls, fiber) != 0 {
		(*CallFrame)(unsafe.Pointer(frame)).Fip = ip
		runtimeError(tls, vm)
		if (*WrenVM)(unsafe.Pointer(vm)).Ffiber == libc.UintptrFromInt32(0) {
			return int32(WREN_RESULT_RUNTIME_ERROR)
		}
		fiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
		frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames-int32(1))*24
		stackStart = (*CallFrame)(unsafe.Pointer(frame)).FstackStart
		ip = (*CallFrame)(unsafe.Pointer(frame)).Fip
		fn = (*ObjClosure)(unsafe.Pointer((*CallFrame)(unsafe.Pointer(frame)).Fclosure)).Ffn
		goto loop
	}
	v130 = fiber + 32
	v129 = *(*uintptr)(unsafe.Pointer(v130))
	*(*uintptr)(unsafe.Pointer(v130)) += 8
	*(*Value)(unsafe.Pointer(v129)) = result1
	goto loop
_79:
	;
	// A CODE_END should always be preceded by a CODE_RETURN. If we get here,
	// the compiler generated wrong code.
	libc.X__builtin_unreachable(tls)
_80:
	;
	// We should only exit this function from an explicit return from CODE_RETURN
	// or a runtime error.
	libc.X__builtin_unreachable(tls)
	return int32(WREN_RESULT_RUNTIME_ERROR)
}

func XwrenMakeCallHandle(tls *libc.TLS, vm uintptr, signature uintptr) (r uintptr) {
	var fn, value uintptr
	var i, i1, method, numParams, signatureLength int32
	_, _, _, _, _, _, _ = fn, i, i1, method, numParams, signatureLength, value
	signatureLength = libc.Int32FromUint64(libc.Xstrlen(tls, signature))
	// Count the number parameters the method expects.
	numParams = 0
	if libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(signature + uintptr(signatureLength-int32(1))))) == int32(')') {
		i = signatureLength - int32(1)
		for {
			if !(i > 0 && libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(signature + uintptr(i)))) != int32('(')) {
				break
			}
			if libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(signature + uintptr(i)))) == int32('_') {
				numParams++
			}
			goto _1
		_1:
			;
			i--
		}
	}
	// Count subscript arguments.
	if libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(signature))) == int32('[') {
		i1 = 0
		for {
			if !(i1 < signatureLength && libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(signature + uintptr(i1)))) != int32(']')) {
				break
			}
			if libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(signature + uintptr(i1)))) == int32('_') {
				numParams++
			}
			goto _2
		_2:
			;
			i1++
		}
	}
	// Add the signatue to the method table.
	method = XwrenSymbolTableEnsure(tls, vm, vm+336, signature, libc.Uint64FromInt32(signatureLength))
	// Create a little stub function that assumes the arguments are on the stack
	// and calls the method.
	fn = XwrenNewFunction(tls, vm, libc.UintptrFromInt32(0), numParams+int32(1))
	// Wrap the function in a closure and then in a handle. Do this here so it
	// doesn't get collected as we fill it in.
	value = XwrenMakeHandle(tls, vm, wrenObjectToValue6(tls, fn))
	(*WrenHandle)(unsafe.Pointer(value)).Fvalue = wrenObjectToValue6(tls, XwrenNewClosure(tls, vm, fn))
	XwrenByteBufferWrite(tls, vm, fn+24, libc.Uint8FromInt32(int32(CODE_CALL_0)+numParams))
	XwrenByteBufferWrite(tls, vm, fn+24, libc.Uint8FromInt32(method>>int32(8)&int32(0xff)))
	XwrenByteBufferWrite(tls, vm, fn+24, libc.Uint8FromInt32(method&int32(0xff)))
	XwrenByteBufferWrite(tls, vm, fn+24, uint8(CODE_RETURN))
	XwrenByteBufferWrite(tls, vm, fn+24, uint8(CODE_END))
	XwrenIntBufferFill(tls, vm, (*ObjFn)(unsafe.Pointer(fn)).Fdebug+8, 0, int32(5))
	XwrenFunctionBindName(tls, vm, fn, signature, signatureLength)
	return value
}

func XwrenCall(tls *libc.TLS, vm uintptr, method uintptr) (r WrenInterpretResult) {
	var closure uintptr
	var result WrenInterpretResult
	_, _ = closure, result
	closure = uintptr((*WrenHandle)(unsafe.Pointer(method)).Fvalue & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// Clear the API stack. Now that wrenCall() has control, we no longer need
	// it. We use this being non-null to tell if re-entrant calls to foreign
	// methods are happening, so it's important to clear it out now so that you
	// can call foreign methods from within calls to wrenCall().
	(*WrenVM)(unsafe.Pointer(vm)).FapiStack = libc.UintptrFromInt32(0)
	// Discard any extra temporary slots. We take for granted that the stub
	// function has exactly one slot for each argument.
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).FstackTop = (*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Fstack + uintptr((*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).FmaxSlots)*8
	wrenCallFunction6(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).Ffiber, closure, 0)
	result = runInterpreter(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).Ffiber)
	// If the call didn't abort, then set up the API stack to point to the
	// beginning of the stack so the host can access the call's return value.
	if (*WrenVM)(unsafe.Pointer(vm)).Ffiber != libc.UintptrFromInt32(0) {
		(*WrenVM)(unsafe.Pointer(vm)).FapiStack = (*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Fstack
	}
	return result
}

func XwrenMakeHandle(tls *libc.TLS, vm uintptr, value Value) (r uintptr) {
	var handle uintptr
	_ = handle
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPushRoot(tls, vm, uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	}
	// Make a handle for it.
	handle = XwrenReallocate(tls, vm, libc.UintptrFromInt32(0), uint64(0), uint64(24))
	(*WrenHandle)(unsafe.Pointer(handle)).Fvalue = value
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPopRoot(tls, vm)
	}
	// Add it to the front of the linked list of handles.
	if (*WrenVM)(unsafe.Pointer(vm)).Fhandles != libc.UintptrFromInt32(0) {
		(*WrenHandle)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Fhandles)).Fprev = handle
	}
	(*WrenHandle)(unsafe.Pointer(handle)).Fprev = libc.UintptrFromInt32(0)
	(*WrenHandle)(unsafe.Pointer(handle)).Fnext = (*WrenVM)(unsafe.Pointer(vm)).Fhandles
	(*WrenVM)(unsafe.Pointer(vm)).Fhandles = handle
	return handle
}

func XwrenReleaseHandle(tls *libc.TLS, vm uintptr, handle uintptr) {
	// Update the VM's head pointer if we're releasing the first handle.
	if (*WrenVM)(unsafe.Pointer(vm)).Fhandles == handle {
		(*WrenVM)(unsafe.Pointer(vm)).Fhandles = (*WrenHandle)(unsafe.Pointer(handle)).Fnext
	}
	// Unlink it from the list.
	if (*WrenHandle)(unsafe.Pointer(handle)).Fprev != libc.UintptrFromInt32(0) {
		(*WrenHandle)(unsafe.Pointer((*WrenHandle)(unsafe.Pointer(handle)).Fprev)).Fnext = (*WrenHandle)(unsafe.Pointer(handle)).Fnext
	}
	if (*WrenHandle)(unsafe.Pointer(handle)).Fnext != libc.UintptrFromInt32(0) {
		(*WrenHandle)(unsafe.Pointer((*WrenHandle)(unsafe.Pointer(handle)).Fnext)).Fprev = (*WrenHandle)(unsafe.Pointer(handle)).Fprev
	}
	// Clear it out. This isn't strictly necessary since we're going to free it,
	// but it makes for easier debugging.
	(*WrenHandle)(unsafe.Pointer(handle)).Fprev = libc.UintptrFromInt32(0)
	(*WrenHandle)(unsafe.Pointer(handle)).Fnext = libc.UintptrFromInt32(0)
	(*WrenHandle)(unsafe.Pointer(handle)).Fvalue = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	XwrenReallocate(tls, vm, handle, uint64(0), uint64(0))
}

func XwrenInterpret(tls *libc.TLS, vm uintptr, module uintptr, source uintptr) (r WrenInterpretResult) {
	var closure, fiber uintptr
	_, _ = closure, fiber
	closure = XwrenCompileSource(tls, vm, module, source, uint8(false1), uint8(true1))
	if closure == libc.UintptrFromInt32(0) {
		return int32(WREN_RESULT_COMPILE_ERROR)
	}
	XwrenPushRoot(tls, vm, closure)
	fiber = XwrenNewFiber(tls, vm, closure)
	XwrenPopRoot(tls, vm) // closure.
	(*WrenVM)(unsafe.Pointer(vm)).FapiStack = libc.UintptrFromInt32(0)
	return runInterpreter(tls, vm, fiber)
}

func XwrenCompileSource(tls *libc.TLS, vm uintptr, module uintptr, source uintptr, isExpression uint8, printErrors uint8) (r uintptr) {
	var closure uintptr
	var nameValue Value
	_, _ = closure, nameValue
	nameValue = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	if module != libc.UintptrFromInt32(0) {
		nameValue = XwrenNewString(tls, vm, module)
		XwrenPushRoot(tls, vm, uintptr(nameValue & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	}
	closure = compileInModule(tls, vm, nameValue, source, isExpression, printErrors)
	if module != libc.UintptrFromInt32(0) {
		XwrenPopRoot(tls, vm)
	} // nameValue.
	return closure
}

func XwrenGetModuleVariable(tls *libc.TLS, vm uintptr, moduleName Value, variableName Value) (r Value) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var module uintptr
	_ = module
	module = getModule(tls, vm, moduleName)
	if module == libc.UintptrFromInt32(0) {
		(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = XwrenStringFormat(tls, vm, __ccgo_ts+16851, libc.VaList(bp+8, moduleName))
		return libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	}
	return getModuleVariable(tls, vm, module, variableName)
}

func XwrenFindVariable(tls *libc.TLS, vm uintptr, module uintptr, name uintptr) (r Value) {
	var symbol int32
	_ = symbol
	symbol = XwrenSymbolTableFind(tls, module+40, name, libc.Xstrlen(tls, name))
	return *(*Value)(unsafe.Pointer((*ObjModule)(unsafe.Pointer(module)).Fvariables.Fdata + uintptr(symbol)*8))
}

func XwrenDeclareVariable(tls *libc.TLS, vm uintptr, module uintptr, name uintptr, length size_t, line int32) (r int32) {
	if (*ObjModule)(unsafe.Pointer(module)).Fvariables.Fcount == int32(MAX_MODULE_VARS) {
		return -int32(2)
	}
	// Implicitly defined variables get a "value" that is the line where the
	// variable is first used. We'll use that later to report an error on the
	// right line.
	XwrenValueBufferWrite(tls, vm, module+24, wrenNumToValue6(tls, float64(line)))
	return XwrenSymbolTableAdd(tls, vm, module+40, name, length)
}

func XwrenDefineVariable(tls *libc.TLS, vm uintptr, module uintptr, name uintptr, length size_t, value Value, line uintptr) (r int32) {
	var symbol int32
	_ = symbol
	if (*ObjModule)(unsafe.Pointer(module)).Fvariables.Fcount == int32(MAX_MODULE_VARS) {
		return -int32(2)
	}
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPushRoot(tls, vm, uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	}
	// See if the variable is already explicitly or implicitly declared.
	symbol = XwrenSymbolTableFind(tls, module+40, name, length)
	if symbol == -int32(1) {
		// Brand new variable.
		symbol = XwrenSymbolTableAdd(tls, vm, module+40, name, length)
		XwrenValueBufferWrite(tls, vm, module+24, value)
	} else {
		if *(*Value)(unsafe.Pointer((*ObjModule)(unsafe.Pointer(module)).Fvariables.Fdata + uintptr(symbol)*8))&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
			// An implicitly declared variable's value will always be a number.
			// Now we have a real definition.
			if line != 0 {
				*(*int32)(unsafe.Pointer(line)) = int32(wrenValueToNum6(tls, *(*Value)(unsafe.Pointer((*ObjModule)(unsafe.Pointer(module)).Fvariables.Fdata + uintptr(symbol)*8))))
			}
			*(*Value)(unsafe.Pointer((*ObjModule)(unsafe.Pointer(module)).Fvariables.Fdata + uintptr(symbol)*8)) = value
			// If this was a localname we want to error if it was
			// referenced before this definition.
			if wrenIsLocalName6(tls, name) != 0 {
				symbol = -int32(3)
			}
		} else {
			// Already explicitly declared.
			symbol = -int32(1)
		}
	}
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		XwrenPopRoot(tls, vm)
	}
	return symbol
}

// C documentation
//
//	// TODO: Inline?
func XwrenPushRoot(tls *libc.TLS, vm uintptr, obj uintptr) {
	var v1 int32
	var v2 uintptr
	_, _ = v1, v2
	v2 = vm + 216
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2))++
	*(*uintptr)(unsafe.Pointer(vm + 152 + uintptr(v1)*8)) = obj
}

func XwrenPopRoot(tls *libc.TLS, vm uintptr) {
	(*WrenVM)(unsafe.Pointer(vm)).FnumTempRoots--
}

func XwrenGetSlotCount(tls *libc.TLS, vm uintptr) (r int32) {
	if (*WrenVM)(unsafe.Pointer(vm)).FapiStack == libc.UintptrFromInt32(0) {
		return 0
	}
	return int32((int64((*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).FstackTop) - int64((*WrenVM)(unsafe.Pointer(vm)).FapiStack)) / 8)
}

func XwrenEnsureSlots(tls *libc.TLS, vm uintptr, numSlots int32) {
	var currentSize, needed int32
	_, _ = currentSize, needed
	// If we don't have a fiber accessible, create one for the API to use.
	if (*WrenVM)(unsafe.Pointer(vm)).FapiStack == libc.UintptrFromInt32(0) {
		(*WrenVM)(unsafe.Pointer(vm)).Ffiber = XwrenNewFiber(tls, vm, libc.UintptrFromInt32(0))
		(*WrenVM)(unsafe.Pointer(vm)).FapiStack = (*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Fstack
	}
	currentSize = int32((int64((*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).FstackTop) - int64((*WrenVM)(unsafe.Pointer(vm)).FapiStack)) / 8)
	if currentSize >= numSlots {
		return
	}
	// Grow the stack if needed.
	needed = int32((int64((*WrenVM)(unsafe.Pointer(vm)).FapiStack)-int64((*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Fstack))/8) + numSlots
	XwrenEnsureStack(tls, vm, (*WrenVM)(unsafe.Pointer(vm)).Ffiber, needed)
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).FstackTop = (*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(numSlots)*8
}

// C documentation
//
//	// Ensures that [slot] is a valid index into the API's stack of slots.
func validateApiSlot(tls *libc.TLS, vm uintptr, slot int32) {
}

// C documentation
//
//	// Gets the type of the object in [slot].
func XwrenGetSlotType(tls *libc.TLS, vm uintptr, slot int32) (r WrenType) {
	validateApiSlot(tls, vm, slot)
	if wrenIsBool6(tls, *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8))) != 0 {
		return int32(WREN_TYPE_BOOL)
	}
	if *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8))&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
		return int32(WREN_TYPE_NUM)
	}
	if wrenIsObjType6(tls, *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)), int32(OBJ_FOREIGN)) != 0 {
		return int32(WREN_TYPE_FOREIGN)
	}
	if wrenIsObjType6(tls, *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)), int32(OBJ_LIST)) != 0 {
		return int32(WREN_TYPE_LIST)
	}
	if wrenIsObjType6(tls, *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)), int32(OBJ_MAP)) != 0 {
		return int32(WREN_TYPE_MAP)
	}
	if *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) {
		return int32(WREN_TYPE_NULL)
	}
	if wrenIsObjType6(tls, *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)), int32(OBJ_STRING)) != 0 {
		return int32(WREN_TYPE_STRING)
	}
	return int32(WREN_TYPE_UNKNOWN)
}

func XwrenGetSlotBool(tls *libc.TLS, vm uintptr, slot int32) (r uint8) {
	validateApiSlot(tls, vm, slot)
	return libc.BoolUint8(*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE)))
}

func XwrenGetSlotBytes(tls *libc.TLS, vm uintptr, slot int32, length uintptr) (r uintptr) {
	var string1 uintptr
	_ = string1
	validateApiSlot(tls, vm, slot)
	string1 = uintptr(*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	*(*int32)(unsafe.Pointer(length)) = libc.Int32FromUint32((*ObjString)(unsafe.Pointer(string1)).Flength)
	return string1 + 32
}

func XwrenGetSlotDouble(tls *libc.TLS, vm uintptr, slot int32) (r float64) {
	validateApiSlot(tls, vm, slot)
	return wrenValueToNum6(tls, *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)))
}

func XwrenGetSlotForeign(tls *libc.TLS, vm uintptr, slot int32) (r uintptr) {
	validateApiSlot(tls, vm, slot)
	return uintptr(*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))) + 24
}

func XwrenGetSlotString(tls *libc.TLS, vm uintptr, slot int32) (r uintptr) {
	validateApiSlot(tls, vm, slot)
	return uintptr(*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))) + 32
}

func XwrenGetSlotHandle(tls *libc.TLS, vm uintptr, slot int32) (r uintptr) {
	validateApiSlot(tls, vm, slot)
	return XwrenMakeHandle(tls, vm, *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)))
}

// C documentation
//
//	// Stores [value] in [slot] in the foreign call stack.
func setSlot(tls *libc.TLS, vm uintptr, slot int32, value Value) {
	validateApiSlot(tls, vm, slot)
	*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)) = value
}

func XwrenSetSlotBool(tls *libc.TLS, vm uintptr, slot int32, value uint8) {
	var v1 uint64
	_ = v1
	if value != 0 {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE))
	} else {
		v1 = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE))
	}
	setSlot(tls, vm, slot, v1)
}

func XwrenSetSlotBytes(tls *libc.TLS, vm uintptr, slot int32, bytes uintptr, length size_t) {
	setSlot(tls, vm, slot, XwrenNewStringLength(tls, vm, bytes, length))
}

func XwrenSetSlotDouble(tls *libc.TLS, vm uintptr, slot int32, value float64) {
	setSlot(tls, vm, slot, wrenNumToValue6(tls, value))
}

func XwrenSetSlotNewForeign(tls *libc.TLS, vm uintptr, slot int32, classSlot int32, size size_t) (r uintptr) {
	var classObj, foreign uintptr
	_, _ = classObj, foreign
	validateApiSlot(tls, vm, slot)
	validateApiSlot(tls, vm, classSlot)
	classObj = uintptr(*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(classSlot)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	foreign = XwrenNewForeign(tls, vm, classObj, size)
	*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)) = wrenObjectToValue6(tls, foreign)
	return foreign + 24
}

func XwrenSetSlotNewList(tls *libc.TLS, vm uintptr, slot int32) {
	setSlot(tls, vm, slot, wrenObjectToValue6(tls, XwrenNewList(tls, vm, uint32(0))))
}

func XwrenSetSlotNewMap(tls *libc.TLS, vm uintptr, slot int32) {
	setSlot(tls, vm, slot, wrenObjectToValue6(tls, XwrenNewMap(tls, vm)))
}

func XwrenSetSlotNull(tls *libc.TLS, vm uintptr, slot int32) {
	setSlot(tls, vm, slot, libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)))
}

func XwrenSetSlotString(tls *libc.TLS, vm uintptr, slot int32, text uintptr) {
	setSlot(tls, vm, slot, XwrenNewString(tls, vm, text))
}

func XwrenSetSlotHandle(tls *libc.TLS, vm uintptr, slot int32, handle uintptr) {
	setSlot(tls, vm, slot, (*WrenHandle)(unsafe.Pointer(handle)).Fvalue)
}

func XwrenGetListCount(tls *libc.TLS, vm uintptr, slot int32) (r int32) {
	var elements ValueBuffer
	_ = elements
	validateApiSlot(tls, vm, slot)
	elements = (*ObjList)(unsafe.Pointer(uintptr(*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).Felements
	return elements.Fcount
}

func XwrenGetListElement(tls *libc.TLS, vm uintptr, listSlot int32, index int32, elementSlot int32) {
	var elements ValueBuffer
	var usedIndex uint32_t
	_, _ = elements, usedIndex
	validateApiSlot(tls, vm, listSlot)
	validateApiSlot(tls, vm, elementSlot)
	elements = (*ObjList)(unsafe.Pointer(uintptr(*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(listSlot)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).Felements
	usedIndex = XwrenValidateIndex(tls, libc.Uint32FromInt32(elements.Fcount), int64(index))
	*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(elementSlot)*8)) = *(*Value)(unsafe.Pointer(elements.Fdata + uintptr(usedIndex)*8))
}

func XwrenSetListElement(tls *libc.TLS, vm uintptr, listSlot int32, index int32, elementSlot int32) {
	var list uintptr
	var usedIndex uint32_t
	_, _ = list, usedIndex
	validateApiSlot(tls, vm, listSlot)
	validateApiSlot(tls, vm, elementSlot)
	list = uintptr(*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(listSlot)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	usedIndex = XwrenValidateIndex(tls, libc.Uint32FromInt32((*ObjList)(unsafe.Pointer(list)).Felements.Fcount), int64(index))
	*(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(list)).Felements.Fdata + uintptr(usedIndex)*8)) = *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(elementSlot)*8))
}

func XwrenInsertInList(tls *libc.TLS, vm uintptr, listSlot int32, index int32, elementSlot int32) {
	var list uintptr
	_ = list
	validateApiSlot(tls, vm, listSlot)
	validateApiSlot(tls, vm, elementSlot)
	list = uintptr(*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(listSlot)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	// Negative indices count from the end.
	// We don't use wrenValidateIndex here because insert allows 1 past the end.
	if index < 0 {
		index = (*ObjList)(unsafe.Pointer(list)).Felements.Fcount + int32(1) + index
	}
	XwrenListInsert(tls, vm, list, *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(elementSlot)*8)), libc.Uint32FromInt32(index))
}

func XwrenGetMapCount(tls *libc.TLS, vm uintptr, slot int32) (r int32) {
	var map1 uintptr
	_ = map1
	validateApiSlot(tls, vm, slot)
	map1 = uintptr(*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	return libc.Int32FromUint32((*ObjMap)(unsafe.Pointer(map1)).Fcount)
}

func XwrenGetMapContainsKey(tls *libc.TLS, vm uintptr, mapSlot int32, keySlot int32) (r uint8) {
	var key, value Value
	var map1 uintptr
	_, _, _ = key, map1, value
	validateApiSlot(tls, vm, mapSlot)
	validateApiSlot(tls, vm, keySlot)
	key = *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(keySlot)*8))
	if !(XvalidateKey(tls, vm, key) != 0) {
		return uint8(false1)
	}
	map1 = uintptr(*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(mapSlot)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	value = XwrenMapGet(tls, map1, key)
	return libc.BoolUint8(!(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED))))
}

func XwrenGetMapValue(tls *libc.TLS, vm uintptr, mapSlot int32, keySlot int32, valueSlot int32) {
	var map1 uintptr
	var value Value
	_, _ = map1, value
	validateApiSlot(tls, vm, mapSlot)
	validateApiSlot(tls, vm, keySlot)
	validateApiSlot(tls, vm, valueSlot)
	map1 = uintptr(*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(mapSlot)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	value = XwrenMapGet(tls, map1, *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(keySlot)*8)))
	if value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED)) {
		value = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	}
	*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(valueSlot)*8)) = value
}

func XwrenSetMapValue(tls *libc.TLS, vm uintptr, mapSlot int32, keySlot int32, valueSlot int32) {
	var key, value Value
	var map1 uintptr
	_, _, _ = key, map1, value
	validateApiSlot(tls, vm, mapSlot)
	validateApiSlot(tls, vm, keySlot)
	validateApiSlot(tls, vm, valueSlot)
	key = *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(keySlot)*8))
	if !(XvalidateKey(tls, vm, key) != 0) {
		return
	}
	value = *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(valueSlot)*8))
	map1 = uintptr(*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(mapSlot)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	XwrenMapSet(tls, vm, map1, key, value)
}

func XwrenRemoveMapValue(tls *libc.TLS, vm uintptr, mapSlot int32, keySlot int32, removedValueSlot int32) {
	var key, removed Value
	var map1 uintptr
	_, _, _ = key, map1, removed
	validateApiSlot(tls, vm, mapSlot)
	validateApiSlot(tls, vm, keySlot)
	key = *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(keySlot)*8))
	if !(XvalidateKey(tls, vm, key) != 0) {
		return
	}
	map1 = uintptr(*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(mapSlot)*8)) & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	removed = XwrenMapRemoveKey(tls, vm, map1, key)
	setSlot(tls, vm, removedValueSlot, removed)
}

func XwrenGetVariable(tls *libc.TLS, vm uintptr, module uintptr, name uintptr, slot int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var moduleName Value
	var moduleObj uintptr
	var variableSlot int32
	_, _, _ = moduleName, moduleObj, variableSlot
	moduleName = XwrenStringFormat(tls, vm, __ccgo_ts+16877, libc.VaList(bp+8, module))
	XwrenPushRoot(tls, vm, uintptr(moduleName & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	moduleObj = getModule(tls, vm, moduleName)
	XwrenPopRoot(tls, vm) // moduleName.
	variableSlot = XwrenSymbolTableFind(tls, moduleObj+40, name, libc.Xstrlen(tls, name))
	setSlot(tls, vm, slot, *(*Value)(unsafe.Pointer((*ObjModule)(unsafe.Pointer(moduleObj)).Fvariables.Fdata + uintptr(variableSlot)*8)))
}

func XwrenHasVariable(tls *libc.TLS, vm uintptr, module uintptr, name uintptr) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var moduleName Value
	var moduleObj uintptr
	var variableSlot int32
	_, _, _ = moduleName, moduleObj, variableSlot
	moduleName = XwrenStringFormat(tls, vm, __ccgo_ts+16877, libc.VaList(bp+8, module))
	XwrenPushRoot(tls, vm, uintptr(moduleName & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	//We don't use wrenHasModule since we want to use the module object.
	moduleObj = getModule(tls, vm, moduleName)
	XwrenPopRoot(tls, vm) // moduleName.
	variableSlot = XwrenSymbolTableFind(tls, moduleObj+40, name, libc.Xstrlen(tls, name))
	return libc.BoolUint8(variableSlot != -int32(1))
}

func XwrenHasModule(tls *libc.TLS, vm uintptr, module uintptr) (r uint8) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var moduleName Value
	var moduleObj uintptr
	_, _ = moduleName, moduleObj
	moduleName = XwrenStringFormat(tls, vm, __ccgo_ts+16877, libc.VaList(bp+8, module))
	XwrenPushRoot(tls, vm, uintptr(moduleName & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))
	moduleObj = getModule(tls, vm, moduleName)
	XwrenPopRoot(tls, vm) // moduleName.
	return libc.BoolUint8(moduleObj != libc.UintptrFromInt32(0))
}

func XwrenAbortFiber(tls *libc.TLS, vm uintptr, slot int32) {
	validateApiSlot(tls, vm, slot)
	(*ObjFiber)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).Ffiber)).Ferror1 = *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + uintptr(slot)*8))
}

func XwrenGetUserData(tls *libc.TLS, vm uintptr) (r uintptr) {
	return (*WrenVM)(unsafe.Pointer(vm)).Fconfig.FuserData
}

func XwrenSetUserData(tls *libc.TLS, vm uintptr, userData uintptr) {
	(*WrenVM)(unsafe.Pointer(vm)).Fconfig.FuserData = userData
}

const UINT32_MAX4 = "0xffffffffu"

func __FLOAT_BITS7(tls *libc.TLS, __f float32) (r uint32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint32
		F__f float32
	}
	*(*float32)(unsafe.Pointer(bp)) = __f
	return *(*uint32)(unsafe.Pointer(bp))
}

func __DOUBLE_BITS7(tls *libc.TLS, __f float64) (r uint64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint64
		F__f float64
	}
	*(*float64)(unsafe.Pointer(bp)) = __f
	return *(*uint64)(unsafe.Pointer(bp))
}

func __islessf7(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS7(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS7(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __isless7(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS7(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS7(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessl7(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS7(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS7(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessequalf7(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS7(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS7(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequal7(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS7(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS7(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequall7(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS7(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS7(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessgreaterf7(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS7(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS7(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreater7(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS7(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS7(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreaterl7(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS7(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS7(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __isgreaterf7(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS7(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS7(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreater7(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS7(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS7(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterl7(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS7(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS7(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterequalf7(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS7(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS7(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequal7(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS7(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS7(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequall7(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS7(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS7(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func wrenDoubleFromBits7(tls *libc.TLS, bits uint64_t) (r float64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*uint64_t)(unsafe.Pointer(bp)) = bits
	return *(*float64)(unsafe.Pointer(bp))
}

func wrenDoubleToBits7(tls *libc.TLS, num float64) (r uint64_t) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*float64)(unsafe.Pointer(bp)) = num
	return *(*uint64_t)(unsafe.Pointer(bp))
}

func wrenAppendCallFrame7(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, stackStart uintptr) {
	var frame, v2 uintptr
	var v1 int32
	_, _, _ = frame, v1, v2
	v2 = fiber + 56
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2))++
	frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr(v1)*24
	(*CallFrame)(unsafe.Pointer(frame)).FstackStart = stackStart
	(*CallFrame)(unsafe.Pointer(frame)).Fclosure = closure
	(*CallFrame)(unsafe.Pointer(frame)).Fip = (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).Fcode.Fdata
}

func wrenHasError7(tls *libc.TLS, fiber uintptr) (r uint8) {
	return libc.BoolUint8(!((*ObjFiber)(unsafe.Pointer(fiber)).Ferror1 == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))))
}

func wrenStringEqualsCString7(tls *libc.TLS, a uintptr, b uintptr, length size_t) (r uint8) {
	return libc.BoolUint8(uint64((*ObjString)(unsafe.Pointer(a)).Flength) == length && libc.Xmemcmp(tls, a+32, b, length) == 0)
}

func wrenValuesSame7(tls *libc.TLS, a Value, b Value) (r uint8) {
	return libc.BoolUint8(a == b)
}

func wrenIsBool7(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)))
}

func wrenIsObjType7(tls *libc.TLS, value Value, type1 ObjType) (r uint8) {
	return libc.BoolUint8(value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) && (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Ftype1 == type1)
}

func wrenObjectToValue7(tls *libc.TLS, obj uintptr) (r Value) {
	return libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000) | uint64(obj)
}

func wrenValueToNum7(tls *libc.TLS, value Value) (r float64) {
	return wrenDoubleFromBits7(tls, value)
}

func wrenNumToValue7(tls *libc.TLS, num float64) (r Value) {
	return wrenDoubleToBits7(tls, num)
}

func wrenMapIsValidKey7(tls *libc.TLS, arg Value) (r uint8) {
	return libc.BoolUint8(wrenIsBool7(tls, arg) != 0 || wrenIsObjType7(tls, arg, int32(OBJ_CLASS)) != 0 || arg == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) || arg&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) || wrenIsObjType7(tls, arg, int32(OBJ_RANGE)) != 0 || wrenIsObjType7(tls, arg, int32(OBJ_STRING)) != 0)
}

func wrenCallFunction7(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, numArgs int32) {
	var max, needed, stackSize int32
	_, _, _ = max, needed, stackSize
	if (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames+int32(1) > (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity {
		max = (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity * int32(2)
		(*ObjFiber)(unsafe.Pointer(fiber)).Fframes = XwrenReallocate(tls, vm, (*ObjFiber)(unsafe.Pointer(fiber)).Fframes, uint64(24)*libc.Uint64FromInt32((*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity), uint64(24)*libc.Uint64FromInt32(max))
		(*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity = max
	}
	stackSize = int32((int64((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop) - int64((*ObjFiber)(unsafe.Pointer(fiber)).Fstack)) / 8)
	needed = stackSize + (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).FmaxSlots
	XwrenEnsureStack(tls, vm, fiber, needed)
	wrenAppendCallFrame7(tls, vm, fiber, closure, (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop-uintptr(numArgs)*8)
}

func wrenGetClassInline7(tls *libc.TLS, vm uintptr, value Value) (r uintptr) {
	if value&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	}
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		return (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).FclassObj
	}
	switch libc.Int32FromUint64(value & libc.Uint64FromInt32(libc.Int32FromInt32(MASK_TAG))) {
	case int32(TAG_FALSE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case TAG_NAN:
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	case int32(TAG_NULL):
		return (*WrenVM)(unsafe.Pointer(vm)).FnullClass
	case int32(TAG_TRUE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case int32(TAG_UNDEFINED):
		libc.X__builtin_unreachable(tls)
	}
	libc.X__builtin_unreachable(tls)
	return libc.UintptrFromInt32(0)
}

func wrenIsLocalName7(tls *libc.TLS, name uintptr) (r uint8) {
	return libc.BoolUint8(libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) >= int32('a') && libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) <= int32('z'))
}

func wrenIsFalsyValue7(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)))
}

// C documentation
//
//	// Generated automatically from src/optional/wren_opt_meta.wren. Do not edit.
var metaModuleSource = __ccgo_ts + 16879

func XmetaCompile(tls *libc.TLS, vm uintptr) {
	var closure, currentFiber, fn, module, source uintptr
	var isExpression, printErrors uint8
	_, _, _, _, _, _, _ = closure, currentFiber, fn, isExpression, module, printErrors, source
	source = XwrenGetSlotString(tls, vm, int32(1))
	isExpression = XwrenGetSlotBool(tls, vm, int32(2))
	printErrors = XwrenGetSlotBool(tls, vm, int32(3))
	// TODO: Allow passing in module?
	// Look up the module surrounding the callsite. This is brittle. The -2 walks
	// up the callstack assuming that the meta module has one level of
	// indirection before hitting the user's code. Any change to meta may require
	// this constant to be tweaked.
	currentFiber = (*WrenVM)(unsafe.Pointer(vm)).Ffiber
	fn = (*ObjClosure)(unsafe.Pointer((*(*CallFrame)(unsafe.Pointer((*ObjFiber)(unsafe.Pointer(currentFiber)).Fframes + uintptr((*ObjFiber)(unsafe.Pointer(currentFiber)).FnumFrames-int32(2))*24))).Fclosure)).Ffn
	module = (*ObjModule)(unsafe.Pointer((*ObjFn)(unsafe.Pointer(fn)).Fmodule)).Fname
	closure = XwrenCompileSource(tls, vm, module+32, source, isExpression, printErrors)
	// Return the result. We can't use the public API for this since we have a
	// bare ObjClosure*.
	if closure == libc.UintptrFromInt32(0) {
		*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
	} else {
		*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack)) = wrenObjectToValue7(tls, closure)
	}
}

func XmetaGetModuleVariables(tls *libc.TLS, vm uintptr) {
	var i, i1 int32
	var module, names uintptr
	var moduleValue Value
	_, _, _, _, _ = i, i1, module, moduleValue, names
	XwrenEnsureSlots(tls, vm, int32(3))
	moduleValue = XwrenMapGet(tls, (*WrenVM)(unsafe.Pointer(vm)).Fmodules, *(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack + 1*8)))
	if moduleValue == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_UNDEFINED)) {
		*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
		return
	}
	module = uintptr(moduleValue & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000)))
	names = XwrenNewList(tls, vm, libc.Uint32FromInt32((*ObjModule)(unsafe.Pointer(module)).FvariableNames.Fcount))
	*(*Value)(unsafe.Pointer((*WrenVM)(unsafe.Pointer(vm)).FapiStack)) = wrenObjectToValue7(tls, names)
	// Initialize the elements to null in case a collection happens when we
	// allocate the strings below.
	i = 0
	for {
		if !(i < (*ObjList)(unsafe.Pointer(names)).Felements.Fcount) {
			break
		}
		*(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(names)).Felements.Fdata + uintptr(i)*8)) = libc.Uint64FromInt64(0x7ffc000000000000) | libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))
		goto _1
	_1:
		;
		i++
	}
	i1 = 0
	for {
		if !(i1 < (*ObjList)(unsafe.Pointer(names)).Felements.Fcount) {
			break
		}
		*(*Value)(unsafe.Pointer((*ObjList)(unsafe.Pointer(names)).Felements.Fdata + uintptr(i1)*8)) = wrenObjectToValue7(tls, *(*uintptr)(unsafe.Pointer((*ObjModule)(unsafe.Pointer(module)).FvariableNames.Fdata + uintptr(i1)*8)))
		goto _2
	_2:
		;
		i1++
	}
}

func XwrenMetaSource(tls *libc.TLS) (r uintptr) {
	return metaModuleSource
}

func XwrenMetaBindForeignMethod(tls *libc.TLS, vm uintptr, className uintptr, isStatic uint8, signature uintptr) (r WrenForeignMethodFn) {
	// There is only one foreign method in the meta module.
	if libc.Xstrcmp(tls, signature, __ccgo_ts+17848) == 0 {
		return __ccgo_fp(XmetaCompile)
	}
	if libc.Xstrcmp(tls, signature, __ccgo_ts+17864) == 0 {
		return __ccgo_fp(XmetaGetModuleVariables)
	}
	return libc.UintptrFromInt32(0)
}

func __FLOAT_BITS8(tls *libc.TLS, __f float32) (r uint32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint32
		F__f float32
	}
	*(*float32)(unsafe.Pointer(bp)) = __f
	return *(*uint32)(unsafe.Pointer(bp))
}

func __DOUBLE_BITS8(tls *libc.TLS, __f float64) (r uint64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* __u at bp+0 */ struct {
		F__i [0]uint64
		F__f float64
	}
	*(*float64)(unsafe.Pointer(bp)) = __f
	return *(*uint64)(unsafe.Pointer(bp))
}

func __islessf8(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS8(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS8(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __isless8(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS8(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS8(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessl8(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS8(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS8(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x < __y)
}

func __islessequalf8(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS8(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS8(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequal8(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS8(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS8(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessequall8(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS8(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS8(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x <= __y)
}

func __islessgreaterf8(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS8(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS8(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreater8(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS8(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS8(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __islessgreaterl8(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS8(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS8(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x != __y)
}

func __isgreaterf8(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS8(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS8(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreater8(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS8(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS8(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterl8(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS8(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS8(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x > __y)
}

func __isgreaterequalf8(tls *libc.TLS, __x float_t, __y float_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__FLOAT_BITS8(tls, __x)&uint32(0x7fffffff) > uint32(0x7f800000)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__FLOAT_BITS8(tls, __y)&uint32(0x7fffffff) > uint32(0x7f800000))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequal8(tls *libc.TLS, __x double_t, __y double_t) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS8(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS8(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func __isgreaterequall8(tls *libc.TLS, __x float64, __y float64) (r int32) {
	var v1 int32
	_ = v1
	if libc.BoolInt32(__DOUBLE_BITS8(tls, __x)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52)) != 0 {
		_ = __y
		v1 = libc.Int32FromInt32(1)
	} else {
		v1 = libc.BoolInt32(__DOUBLE_BITS8(tls, __y)&(-libc.Uint64FromUint64(1)>>libc.Int32FromInt32(1)) > libc.Uint64FromUint64(0x7ff)<<libc.Int32FromInt32(52))
	}
	return libc.BoolInt32(!(v1 != 0) && __x >= __y)
}

func wrenDoubleFromBits8(tls *libc.TLS, bits uint64_t) (r float64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*uint64_t)(unsafe.Pointer(bp)) = bits
	return *(*float64)(unsafe.Pointer(bp))
}

func wrenDoubleToBits8(tls *libc.TLS, num float64) (r uint64_t) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* data at bp+0 */ WrenDoubleBits
	*(*float64)(unsafe.Pointer(bp)) = num
	return *(*uint64_t)(unsafe.Pointer(bp))
}

func wrenAppendCallFrame8(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, stackStart uintptr) {
	var frame, v2 uintptr
	var v1 int32
	_, _, _ = frame, v1, v2
	v2 = fiber + 56
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2))++
	frame = (*ObjFiber)(unsafe.Pointer(fiber)).Fframes + uintptr(v1)*24
	(*CallFrame)(unsafe.Pointer(frame)).FstackStart = stackStart
	(*CallFrame)(unsafe.Pointer(frame)).Fclosure = closure
	(*CallFrame)(unsafe.Pointer(frame)).Fip = (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).Fcode.Fdata
}

func wrenHasError8(tls *libc.TLS, fiber uintptr) (r uint8) {
	return libc.BoolUint8(!((*ObjFiber)(unsafe.Pointer(fiber)).Ferror1 == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL))))
}

func wrenStringEqualsCString8(tls *libc.TLS, a uintptr, b uintptr, length size_t) (r uint8) {
	return libc.BoolUint8(uint64((*ObjString)(unsafe.Pointer(a)).Flength) == length && libc.Xmemcmp(tls, a+32, b, length) == 0)
}

func wrenValuesSame8(tls *libc.TLS, a Value, b Value) (r uint8) {
	return libc.BoolUint8(a == b)
}

func wrenIsBool8(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_TRUE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)))
}

func wrenIsObjType8(tls *libc.TLS, value Value, type1 ObjType) (r uint8) {
	return libc.BoolUint8(value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) && (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)|libc.Uint64FromInt64(0x7ffc000000000000))))).Ftype1 == type1)
}

func wrenObjectToValue8(tls *libc.TLS, obj uintptr) (r Value) {
	return libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000) | uint64(obj)
}

func wrenValueToNum8(tls *libc.TLS, value Value) (r float64) {
	return wrenDoubleFromBits8(tls, value)
}

func wrenNumToValue8(tls *libc.TLS, num float64) (r Value) {
	return wrenDoubleToBits8(tls, num)
}

func wrenMapIsValidKey8(tls *libc.TLS, arg Value) (r uint8) {
	return libc.BoolUint8(wrenIsBool8(tls, arg) != 0 || wrenIsObjType8(tls, arg, int32(OBJ_CLASS)) != 0 || arg == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)) || arg&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) || wrenIsObjType8(tls, arg, int32(OBJ_RANGE)) != 0 || wrenIsObjType8(tls, arg, int32(OBJ_STRING)) != 0)
}

func wrenCallFunction8(tls *libc.TLS, vm uintptr, fiber uintptr, closure uintptr, numArgs int32) {
	var max, needed, stackSize int32
	_, _, _ = max, needed, stackSize
	if (*ObjFiber)(unsafe.Pointer(fiber)).FnumFrames+int32(1) > (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity {
		max = (*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity * int32(2)
		(*ObjFiber)(unsafe.Pointer(fiber)).Fframes = XwrenReallocate(tls, vm, (*ObjFiber)(unsafe.Pointer(fiber)).Fframes, uint64(24)*libc.Uint64FromInt32((*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity), uint64(24)*libc.Uint64FromInt32(max))
		(*ObjFiber)(unsafe.Pointer(fiber)).FframeCapacity = max
	}
	stackSize = int32((int64((*ObjFiber)(unsafe.Pointer(fiber)).FstackTop) - int64((*ObjFiber)(unsafe.Pointer(fiber)).Fstack)) / 8)
	needed = stackSize + (*ObjFn)(unsafe.Pointer((*ObjClosure)(unsafe.Pointer(closure)).Ffn)).FmaxSlots
	XwrenEnsureStack(tls, vm, fiber, needed)
	wrenAppendCallFrame8(tls, vm, fiber, closure, (*ObjFiber)(unsafe.Pointer(fiber)).FstackTop-uintptr(numArgs)*8)
}

func wrenGetClassInline8(tls *libc.TLS, vm uintptr, value Value) (r uintptr) {
	if value&libc.Uint64FromInt64(0x7ffc000000000000) != libc.Uint64FromInt64(0x7ffc000000000000) {
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	}
	if value&(libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63)) == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) {
		return (*Obj)(unsafe.Pointer(uintptr(value & ^(libc.Uint64FromInt32(1)<<libc.Int32FromInt32(63) | libc.Uint64FromInt64(0x7ffc000000000000))))).FclassObj
	}
	switch libc.Int32FromUint64(value & libc.Uint64FromInt32(libc.Int32FromInt32(MASK_TAG))) {
	case int32(TAG_FALSE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case TAG_NAN:
		return (*WrenVM)(unsafe.Pointer(vm)).FnumClass
	case int32(TAG_NULL):
		return (*WrenVM)(unsafe.Pointer(vm)).FnullClass
	case int32(TAG_TRUE):
		return (*WrenVM)(unsafe.Pointer(vm)).FboolClass
	case int32(TAG_UNDEFINED):
		libc.X__builtin_unreachable(tls)
	}
	libc.X__builtin_unreachable(tls)
	return libc.UintptrFromInt32(0)
}

func wrenIsLocalName8(tls *libc.TLS, name uintptr) (r uint8) {
	return libc.BoolUint8(libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) >= int32('a') && libc.Int32FromUint8(*(*uint8)(unsafe.Pointer(name))) <= int32('z'))
}

func wrenIsFalsyValue8(tls *libc.TLS, value Value) (r uint8) {
	return libc.BoolUint8(value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_FALSE)) || value == libc.Uint64FromInt64(0x7ffc000000000000)|libc.Uint64FromInt32(libc.Int32FromInt32(TAG_NULL)))
}

// C documentation
//
//	// Generated automatically from src/optional/wren_opt_random.wren. Do not edit.
var randomModuleSource = __ccgo_ts + 17887

// C documentation
//
//	// Implements the well equidistributed long-period linear PRNG (WELL512a).
//	//
//	// https://en.wikipedia.org/wiki/Well_equidistributed_long-period_linear
type Well512 = struct {
	Fstate [16]uint32_t
	Findex uint32_t
}

// C documentation
//
//	// Code from: http://www.lomont.org/Math/Papers/2008/Lomont_PRNG_2008.pdf
func advanceState(tls *libc.TLS, well uintptr) (r uint32_t) {
	var a, b, c, d, v1 uint32_t
	_, _, _, _, _ = a, b, c, d, v1
	a = *(*uint32_t)(unsafe.Pointer(well + uintptr((*Well512)(unsafe.Pointer(well)).Findex)*4))
	c = *(*uint32_t)(unsafe.Pointer(well + uintptr(((*Well512)(unsafe.Pointer(well)).Findex+uint32(13))&uint32(15))*4))
	b = a ^ c ^ a<<libc.Int32FromInt32(16) ^ c<<libc.Int32FromInt32(15)
	c = *(*uint32_t)(unsafe.Pointer(well + uintptr(((*Well512)(unsafe.Pointer(well)).Findex+uint32(9))&uint32(15))*4))
	c ^= c >> libc.Int32FromInt32(11)
	v1 = b ^ c
	*(*uint32_t)(unsafe.Pointer(well + uintptr((*Well512)(unsafe.Pointer(well)).Findex)*4)) = v1
	a = v1
	d = a ^ a<<libc.Int32FromInt32(5)&uint32(0xda442d24)
	(*Well512)(unsafe.Pointer(well)).Findex = ((*Well512)(unsafe.Pointer(well)).Findex + uint32(15)) & uint32(15)
	a = *(*uint32_t)(unsafe.Pointer(well + uintptr((*Well512)(unsafe.Pointer(well)).Findex)*4))
	*(*uint32_t)(unsafe.Pointer(well + uintptr((*Well512)(unsafe.Pointer(well)).Findex)*4)) = a ^ b ^ d ^ a<<libc.Int32FromInt32(2) ^ b<<libc.Int32FromInt32(18) ^ c<<libc.Int32FromInt32(28)
	return *(*uint32_t)(unsafe.Pointer(well + uintptr((*Well512)(unsafe.Pointer(well)).Findex)*4))
}

func randomAllocate(tls *libc.TLS, vm uintptr) {
	var well uintptr
	_ = well
	well = XwrenSetSlotNewForeign(tls, vm, 0, 0, uint64(68))
	(*Well512)(unsafe.Pointer(well)).Findex = uint32(0)
}

// C documentation
//
//	// The Go port targets Linux and follows the fork's glibc seed expansion.
func seedWell(tls *libc.TLS, well uintptr, seed uint32_t) {
	var i, i1, i2, i3 int32
	var word int64_t
	var words [360]uint32_t
	var v1 uint32
	var v3 int64
	_, _, _, _, _, _, _, _ = i, i1, i2, i3, word, words, v1, v3
	if seed != 0 {
		v1 = seed
	} else {
		v1 = uint32(1)
	}
	words[0] = v1
	i = int32(1)
	for {
		if !(i < int32(31)) {
			break
		}
		word = int64(16807) * int64(libc.Int32FromUint32(words[i-int32(1)])) % int64(2147483647)
		if word < 0 {
			v3 = word + int64(2147483647)
		} else {
			v3 = word
		}
		words[i] = libc.Uint32FromInt64(v3)
		goto _2
	_2:
		;
		i++
	}
	i1 = int32(31)
	for {
		if !(i1 < int32(34)) {
			break
		}
		words[i1] = words[i1-int32(31)]
		goto _4
	_4:
		;
		i1++
	}
	i2 = int32(34)
	for {
		if !(i2 < int32(360)) {
			break
		}
		words[i2] = words[i2-int32(31)] + words[i2-int32(3)]
		goto _5
	_5:
		;
		i2++
	}
	i3 = 0
	for {
		if !(i3 < int32(16)) {
			break
		}
		*(*uint32_t)(unsafe.Pointer(well + uintptr(i3)*4)) = words[i3+int32(344)] >> int32(1)
		goto _6
	_6:
		;
		i3++
	}
}

func randomSeed0(tls *libc.TLS, vm uintptr) {
	var well uintptr
	_ = well
	well = XwrenGetSlotForeign(tls, vm, 0)
	seedWell(tls, well, libc.Uint32FromInt64(libc.Xtime(tls, libc.UintptrFromInt32(0))))
}

func randomSeed1(tls *libc.TLS, vm uintptr) {
	var well uintptr
	_ = well
	well = XwrenGetSlotForeign(tls, vm, 0)
	seedWell(tls, well, uint32(XwrenGetSlotDouble(tls, vm, int32(1))))
}

func randomSeed16(tls *libc.TLS, vm uintptr) {
	var i int32
	var well uintptr
	_, _ = i, well
	well = XwrenGetSlotForeign(tls, vm, 0)
	i = 0
	for {
		if !(i < int32(16)) {
			break
		}
		*(*uint32_t)(unsafe.Pointer(well + uintptr(i)*4)) = uint32(XwrenGetSlotDouble(tls, vm, i+int32(1)))
		goto _1
	_1:
		;
		i++
	}
}

func randomFloat(tls *libc.TLS, vm uintptr) {
	var result float64
	var well uintptr
	_, _ = result, well
	well = XwrenGetSlotForeign(tls, vm, 0)
	// A double has 53 bits of precision in its mantissa, and we'd like to take
	// full advantage of that, so we need 53 bits of random source data.
	// First, start with 32 random bits, shifted to the left 21 bits.
	result = float64(float64(advanceState(tls, well)) * float64(libc.Int32FromInt32(1)<<libc.Int32FromInt32(21)))
	// Then add another 21 random bits.
	result += float64(advanceState(tls, well) & libc.Uint32FromInt32(libc.Int32FromInt32(1)<<libc.Int32FromInt32(21)-libc.Int32FromInt32(1)))
	// Now we have a number from 0 - (2^53). Divide be the range to get a double
	// from 0 to 1.0 (half-inclusive).
	result /= float64(9.007199254740992e+15)
	XwrenSetSlotDouble(tls, vm, 0, result)
}

func randomInt0(tls *libc.TLS, vm uintptr) {
	var well uintptr
	_ = well
	well = XwrenGetSlotForeign(tls, vm, 0)
	XwrenSetSlotDouble(tls, vm, 0, float64(advanceState(tls, well)))
}

func XwrenRandomSource(tls *libc.TLS) (r uintptr) {
	return randomModuleSource
}

func XwrenRandomBindForeignClass(tls *libc.TLS, vm uintptr, module uintptr, className uintptr) (r WrenForeignClassMethods) {
	var methods WrenForeignClassMethods
	_ = methods
	methods.Fallocate = __ccgo_fp(randomAllocate)
	methods.Ffinalize = libc.UintptrFromInt32(0)
	return methods
}

func XwrenRandomBindForeignMethod(tls *libc.TLS, vm uintptr, className uintptr, isStatic uint8, signature uintptr) (r WrenForeignMethodFn) {
	if libc.Xstrcmp(tls, signature, __ccgo_ts+16640) == 0 {
		return __ccgo_fp(randomAllocate)
	}
	if libc.Xstrcmp(tls, signature, __ccgo_ts+20510) == 0 {
		return __ccgo_fp(randomSeed0)
	}
	if libc.Xstrcmp(tls, signature, __ccgo_ts+20518) == 0 {
		return __ccgo_fp(randomSeed1)
	}
	if libc.Xstrcmp(tls, signature, __ccgo_ts+20527) == 0 {
		return __ccgo_fp(randomSeed16)
	}
	if libc.Xstrcmp(tls, signature, __ccgo_ts+20566) == 0 {
		return __ccgo_fp(randomFloat)
	}
	if libc.Xstrcmp(tls, signature, __ccgo_ts+20574) == 0 {
		return __ccgo_fp(randomInt0)
	}
	return libc.UintptrFromInt32(0)
}

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

// This table defines all of the parsing rules for the prefix and infix
// expressions in the grammar. Expressions are parsed using a Pratt parser.
//
// See: http://journal.stuffwithstuff.com/2011/03/19/pratt-parsers-expression-parsing-made-easy/

var Xrules = [64]GrammarRule{
	0: {},
	1: {},
	2: {
		Fprecedence: int32(PREC_CALL),
	},
	3: {},
	4: {},
	5: {},
	6: {},
	7: {
		Fprecedence: int32(PREC_CALL),
	},
	8: {
		Fprecedence: int32(PREC_RANGE),
		Fname:       __ccgo_ts,
	},
	9: {
		Fprecedence: int32(PREC_RANGE),
		Fname:       __ccgo_ts + 3,
	},
	10: {},
	11: {
		Fprecedence: int32(PREC_FACTOR),
		Fname:       __ccgo_ts + 7,
	},
	12: {
		Fprecedence: int32(PREC_FACTOR),
		Fname:       __ccgo_ts + 9,
	},
	13: {
		Fprecedence: int32(PREC_FACTOR),
		Fname:       __ccgo_ts + 11,
	},
	14: {},
	15: {
		Fprecedence: int32(PREC_TERM),
		Fname:       __ccgo_ts + 13,
	},
	16: {
		Fprecedence: int32(PREC_TERM),
		Fname:       __ccgo_ts + 15,
	},
	17: {
		Fprecedence: int32(PREC_BITWISE_SHIFT),
		Fname:       __ccgo_ts + 17,
	},
	18: {
		Fprecedence: int32(PREC_BITWISE_SHIFT),
		Fname:       __ccgo_ts + 20,
	},
	19: {
		Fprecedence: int32(PREC_BITWISE_OR),
		Fname:       __ccgo_ts + 23,
	},
	20: {
		Fprecedence: int32(PREC_LOGICAL_OR),
	},
	21: {
		Fprecedence: int32(PREC_BITWISE_XOR),
		Fname:       __ccgo_ts + 25,
	},
	22: {
		Fprecedence: int32(PREC_BITWISE_AND),
		Fname:       __ccgo_ts + 27,
	},
	23: {
		Fprecedence: int32(PREC_LOGICAL_AND),
	},
	24: {
		Fname: __ccgo_ts + 29,
	},
	25: {
		Fname: __ccgo_ts + 31,
	},
	26: {
		Fprecedence: int32(PREC_ASSIGNMENT),
	},
	27: {},
	28: {
		Fprecedence: int32(PREC_COMPARISON),
		Fname:       __ccgo_ts + 33,
	},
	29: {
		Fprecedence: int32(PREC_COMPARISON),
		Fname:       __ccgo_ts + 35,
	},
	30: {
		Fprecedence: int32(PREC_COMPARISON),
		Fname:       __ccgo_ts + 37,
	},
	31: {
		Fprecedence: int32(PREC_COMPARISON),
		Fname:       __ccgo_ts + 40,
	},
	32: {
		Fprecedence: int32(PREC_EQUALITY),
		Fname:       __ccgo_ts + 43,
	},
	33: {
		Fprecedence: int32(PREC_EQUALITY),
		Fname:       __ccgo_ts + 46,
	},
	34: {},
	35: {},
	36: {},
	37: {},
	38: {},
	39: {},
	40: {},
	41: {},
	42: {},
	43: {},
	44: {},
	45: {},
	46: {
		Fprecedence: int32(PREC_IS),
		Fname:       __ccgo_ts + 49,
	},
	47: {},
	48: {},
	49: {},
	50: {},
	51: {},
	52: {},
	53: {},
	54: {},
	55: {},
	56: {},
	57: {},
	58: {},
	59: {},
	60: {},
	61: {},
	62: {},
	63: {},
}

var __ccgo_ts = (*reflect.StringHeader)(unsafe.Pointer(&__ccgo_ts1)).Data

var __ccgo_ts1 = "..\x00...\x00*\x00/\x00%\x00+\x00-\x00<<\x00>>\x00|\x00^\x00&\x00!\x00~\x00<\x00>\x00<=\x00>=\x00==\x00!=\x00is\x00%s: \x00<unknown>\x00Error\x00Error at newline\x00Error at end of file\x00Error at '%.*s'\x00Error at '%.*s...'\x00A function may only contain %d unique constants.\x00this\x00break\x00continue\x00class\x00construct\x00else\x00false\x00for\x00foreign\x00if\x00import\x00as\x00in\x00null\x00return\x00static\x00super\x00true\x00var\x00while\x00Unterminated block comment.\x00Number literal was too large (%d).\x00Unterminated scientific notation.\x00Incomplete %s escape sequence.\x00Invalid %s escape sequence.\x00Unicode\x00Unterminated raw string.\x00Unterminated string.\x00Expect '(' after '%%'.\x00Interpolation may only nest %d levels deep.\x00byte\x00Invalid escape character '%c'.\x00Invalid character '%c'.\x00Invalid byte 0x%x.\x00Variable name cannot be longer than %d characters.\x00Module variable is already defined.\x00Too many module variables defined.\x00Variable '%.*s' referenced before this definition (first use at line %d).\x00Variable is already declared in this scope.\x00Cannot declare more than %d variables in one scope.\x00Expect variable name.\x00Too much code to jump over.\x00Expect '}' at end of block.\x00Expect newline after statement.\x00Methods cannot have more than %d parameters.\x00Method limit of %d reached.\x00init \x00Method names cannot be longer than %d characters.\x00Expect ')' after arguments.\x00\x00Expect '|' after function parameters.\x00 block argument\x00A superclass constructor must have an argument list.\x00Expect ')' after expression.\x00List\x00new()\x00addCore_(_)\x00Expect ']' after list elements.\x00Map\x00Expect ':' after map key.\x00addCore_(_,_)\x00Expect '}' after map entries.\x00Cannot reference a field outside of a class definition.\x00Cannot define fields in a foreign class.\x00Cannot use an instance field in a static method.\x00A class can only have %d fields.\x00Cannot use a static field outside of a class definition.\x00Expect end of string interpolation.\x00join()\x00Cannot use 'super' outside of a method.\x00Expect method name after 'super.'.\x00Cannot use 'this' outside of a method.\x00Expect ']' after arguments.\x00Expect method name after '.'.\x00Expect ':' after then branch of conditional operator.\x00Expect '(' after operator name.\x00Expect ')' after parameter name.\x00Expect '(' after '='.\x00Expect ']' after parameters.\x00Expect ')' after parameters.\x00Expect constructor name after 'construct'.\x00A constructor cannot be a setter.\x00A constructor cannot be a getter.\x00Expected expression.\x00Expect '(' after 'for'.\x00Expect for loop variable name.\x00Expect 'in' after loop variable.\x00Cannot declare more than %d variables in one scope. (Not enough space for for-loops internal variables)\x00seq \x00iter \x00Expect ')' after loop expression.\x00iterate(_)\x00iteratorValue(_)\x00Expect '(' after 'if'.\x00Expect ')' after if condition.\x00Expect '(' after 'while'.\x00Expect ')' after while condition.\x00Cannot use 'break' outside of a loop.\x00Cannot use 'continue' outside of a loop.\x00A constructor cannot return a value.\x00static \x00Class %s already defines a %smethod '%s'.\x00Expect a Bool, Num, String or Identifier literal for an attribute value.\x00Expected attributes in group, group cannot be empty.\x00Expect name for attribute key.\x00Expected ')' after grouped attributes.\x00Expect an equal, newline or grouping after an attribute key.\x00Expect an attribute definition after #.\x00Expect newline after attribute.\x00Expect method definition.\x00A constructor cannot be static.\x00Expect '{' to begin method body.\x00Object\x00Expect '{' after class declaration.\x00Expect newline after definition in class.\x00Expect a string after 'import'.\x00Expect 'class' after 'foreign'.\x00\ufeff\x00Expect end of expression.\x00Expect end of file.\x00Variable is used but not defined.\x00(script)\x00Attributes can only specified before a class or a method\x00ClassAttributes\x00new(_,_)\x00foreign \x00%s%s%.*s\x00class Bool {}\nclass Fiber {}\nclass Fn {}\nclass Null {}\nclass Num {}\n\nclass Sequence {\n  all(f) {\n    var result = true\n    for (element in this) {\n      result = f.call(element)\n      if (!result) return result\n    }\n    return result\n  }\n\n  any(f) {\n    var result = false\n    for (element in this) {\n      result = f.call(element)\n      if (result) return result\n    }\n    return result\n  }\n\n  contains(element) {\n    for (item in this) {\n      if (element == item) return true\n    }\n    return false\n  }\n\n  count {\n    var result = 0\n    for (element in this) {\n      result = result + 1\n    }\n    return result\n  }\n\n  count(f) {\n    var result = 0\n    for (element in this) {\n      if (f.call(element)) result = result + 1\n    }\n    return result\n  }\n\n  each(f) {\n    for (element in this) {\n      f.call(element)\n    }\n  }\n\n  isEmpty { iterate(null) ? false : true }\n\n  map(transformation) { MapSequence.new(this, transformation) }\n\n  skip(count) {\n    if (!(count is Num) || !count.isInteger || count < 0) {\n      Fiber.abort(\"Count must be a non-negative integer.\")\n    }\n\n    return SkipSequence.new(this, count)\n  }\n\n  take(count) {\n    if (!(count is Num) || !count.isInteger || count < 0) {\n      Fiber.abort(\"Count must be a non-negative integer.\")\n    }\n\n    return TakeSequence.new(this, count)\n  }\n\n  where(predicate) { WhereSequence.new(this, predicate) }\n\n  reduce(acc, f) {\n    for (element in this) {\n      acc = f.call(acc, element)\n    }\n    return acc\n  }\n\n  reduce(f) {\n    var iter = iterate(null)\n    if (!iter) Fiber.abort(\"Can't reduce an empty sequence.\")\n\n    // Seed with the first element.\n    var result = iteratorValue(iter)\n    while (iter = iterate(iter)) {\n      result = f.call(result, iteratorValue(iter))\n    }\n\n    return result\n  }\n\n  join() { join(\"\") }\n\n  join(sep) {\n    var first = true\n    var result = \"\"\n\n    for (element in this) {\n      if (!first) result = result + sep\n      first = false\n      result = result + element.toString\n    }\n\n    return result\n  }\n\n  toList {\n    var result = List.new()\n    for (element in this) {\n      result.add(element)\n    }\n    return result\n  }\n}\n\nclass MapSequence is Sequence {\n  construct new(sequence, fn) {\n    _sequence = sequence\n    _fn = fn\n  }\n\n  iterate(iterator) { _sequence.iterate(iterator) }\n  iteratorValue(iterator) { _fn.call(_sequence.iteratorValue(iterator)) }\n}\n\nclass SkipSequence is Sequence {\n  construct new(sequence, count) {\n    _sequence = sequence\n    _count = count\n  }\n\n  iterate(iterator) {\n    if (iterator) {\n      return _sequence.iterate(iterator)\n    } else {\n      iterator = _sequence.iterate(iterator)\n      var count = _count\n      while (count > 0 && iterator) {\n        iterator = _sequence.iterate(iterator)\n        count = count - 1\n      }\n      return iterator\n    }\n  }\n\n  iteratorValue(iterator) { _sequence.iteratorValue(iterator) }\n}\n\nclass TakeSequence is Sequence {\n  construct new(sequence, count) {\n    _sequence = sequence\n    _count = count\n  }\n\n  iterate(iterator) {\n    if (!iterator) _taken = 1 else _taken = _taken + 1\n    return _taken > _count ? null : _sequence.iterate(iterator)\n  }\n\n  iteratorValue(iterator) { _sequence.iteratorValue(iterator) }\n}\n\nclass WhereSequence is Sequence {\n  construct new(sequence, fn) {\n    _sequence = sequence\n    _fn = fn\n  }\n\n  iterate(iterator) {\n    while (iterator = _sequence.iterate(iterator)) {\n      if (_fn.call(_sequence.iteratorValue(iterator))) break\n    }\n    return iterator\n  }\n\n  iteratorValue(iterator) { _sequence.iteratorValue(iterator) }\n}\n\nclass String is Sequence {\n  bytes { StringByteSequence.new(this) }\n  codePoints { StringCodePointSequence.new(this) }\n\n  split(delimiter) {\n    if (!(delimiter is String) || delimiter.isEmpty) {\n      Fiber.abort(\"Delimiter must be a non-empty string.\")\n    }\n\n    var result = []\n\n    var last = 0\n    var index = 0\n\n    var delimSize = delimiter.byteCount_\n    var size = byteCount_\n\n    while (last < size && (index = indexOf(delimiter, last)) != -1) {\n      result.add(this[last...index])\n      last = index + delimSize\n    }\n\n    if (last < size) {\n      result.add(this[last..-1])\n    } else {\n      result.add(\"\")\n    }\n    return result\n  }\n\n  replace(from, to) {\n    if (!(from is String) || from.isEmpty) {\n      Fiber.abort(\"From must be a non-empty string.\")\n    } else if (!(to is String)) {\n      Fiber.abort(\"To must be a string.\")\n    }\n\n    var result = \"\"\n\n    var last = 0\n    var index = 0\n\n    var fromSize = from.byteCount_\n    var size = byteCount_\n\n    while (last < size && (index = indexOf(from, last)) != -1) {\n      result = result + this[last...index] + to\n      last = index + fromSize\n    }\n\n    if (last < size) result = result + this[last..-1]\n\n    return result\n  }\n\n  trim() { trim_(\"\\t\\r\\n \", true, true) }\n  trim(chars) { trim_(chars, true, true) }\n  trimEnd() { trim_(\"\\t\\r\\n \", false, true) }\n  trimEnd(chars) { trim_(chars, false, true) }\n  trimStart() { trim_(\"\\t\\r\\n \", true, false) }\n  trimStart(chars) { trim_(chars, true, false) }\n\n  trim_(chars, trimStart, trimEnd) {\n    if (!(chars is String)) {\n      Fiber.abort(\"Characters must be a string.\")\n    }\n\n    var codePoints = chars.codePoints.toList\n\n    var start\n    if (trimStart) {\n      while (start = iterate(start)) {\n        if (!codePoints.contains(codePointAt_(start))) break\n      }\n\n      if (start == false) return \"\"\n    } else {\n      start = 0\n    }\n\n    var end\n    if (trimEnd) {\n      end = byteCount_ - 1\n      while (end >= start) {\n        var codePoint = codePointAt_(end)\n        if (codePoint != -1 && !codePoints.contains(codePoint)) break\n        end = end - 1\n      }\n\n      if (end < start) return \"\"\n    } else {\n      end = -1\n    }\n\n    return this[start..end]\n  }\n\n  *(count) {\n    if (!(count is Num) || !count.isInteger || count < 0) {\n      Fiber.abort(\"Count must be a non-negative integer.\")\n    }\n\n    var result = \"\"\n    for (i in 0...count) {\n      result = result + this\n    }\n    return result\n  }\n}\n\nclass StringByteSequence is Sequence {\n  construct new(string) {\n    _string = string\n  }\n\n  [index] { _string.byteAt_(index) }\n  iterate(iterator) { _string.iterateByte_(iterator) }\n  iteratorValue(iterator) { _string.byteAt_(iterator) }\n\n  count { _string.byteCount_ }\n}\n\nclass StringCodePointSequence is Sequence {\n  construct new(string) {\n    _string = string\n  }\n\n  [index] { _string.codePointAt_(index) }\n  iterate(iterator) { _string.iterate(iterator) }\n  iteratorValue(iterator) { _string.codePointAt_(iterator) }\n\n  count { _string.count }\n}\n\nclass List is Sequence {\n  addAll(other) {\n    for (element in other) {\n      add(element)\n    }\n    return other\n  }\n\n  sort() { sort {|low, high| low < high } }\n\n  sort(comparer) {\n    if (!(comparer is Fn)) {\n      Fiber.abort(\"Comparer must be a function.\")\n    }\n    quicksort_(0, count - 1, comparer)\n    return this\n  }\n\n  quicksort_(low, high, comparer) {\n    if (low < high) {\n      var p = partition_(low, high, comparer)\n      quicksort_(low, p - 1, comparer)\n      quicksort_(p + 1, high, comparer)\n    }\n  }\n\n  partition_(low, high, comparer) {\n    var p = this[high]\n    var i = low - 1\n    for (j in low..(high-1)) {\n      if (comparer.call(this[j], p)) {  \n        i = i + 1\n        var t = this[i]\n        this[i] = this[j]\n        this[j] = t\n      }\n    }\n    var t = this[i+1]\n    this[i+1] = this[high]\n    this[high] = t\n    return i+1\n  }\n\n  toString { \"[%(join(\", \"))]\" }\n\n  +(other) {\n    var result = this[0..-1]\n    for (element in other) {\n      result.add(element)\n    }\n    return result\n  }\n\n  *(count) {\n    if (!(count is Num) || !count.isInteger || count < 0) {\n      Fiber.abort(\"Count must be a non-negative integer.\")\n    }\n\n    var result = []\n    for (i in 0...count) {\n      result.addAll(this)\n    }\n    return result\n  }\n}\n\nclass Map is Sequence {\n  keys { MapKeySequence.new(this) }\n  values { MapValueSequence.new(this) }\n\n  toString {\n    var first = true\n    var result = \"{\"\n\n    for (key in keys) {\n      if (!first) result = result + \", \"\n      first = false\n      result = result + \"%(key): %(this[key])\"\n    }\n\n    return result + \"}\"\n  }\n\n  iteratorValue(iterator) {\n    return MapEntry.new(\n        keyIteratorValue_(iterator),\n        valueIteratorValue_(iterator))\n  }\n}\n\nclass MapEntry {\n  construct new(key, value) {\n    _key = key\n    _value = value\n  }\n\n  key { _key }\n  value { _value }\n\n  toString { \"%(_key):%(_value)\" }\n}\n\nclass MapKeySequence is Sequence {\n  construct new(map) {\n    _map = map\n  }\n\n  iterate(n) { _map.iterate(n) }\n  iteratorValue(iterator) { _map.keyIteratorValue_(iterator) }\n}\n\nclass MapValueSequence is Sequence {\n  construct new(map) {\n    _map = map\n  }\n\n  iterate(n) { _map.iterate(n) }\n  iteratorValue(iterator) { _map.valueIteratorValue_(iterator) }\n}\n\nclass Range is Sequence {}\n\nclass System {\n  static print() {\n    writeString_(\"\\n\")\n  }\n\n  static print(obj) {\n    writeObject_(obj)\n    writeString_(\"\\n\")\n    return obj\n  }\n\n  static printAll(sequence) {\n    for (object in sequence) writeObject_(object)\n    writeString_(\"\\n\")\n  }\n\n  static write(obj) {\n    writeObject_(obj)\n    return obj\n  }\n\n  static writeAll(sequence) {\n    for (object in sequence) writeObject_(object)\n  }\n\n  static writeObject_(obj) {\n    var string = obj.toString\n    if (string is String) {\n      writeString_(string)\n    } else {\n      writeString_(\"[invalid toString]\")\n    }\n  }\n}\n\nclass ClassAttributes {\n  self { _attributes }\n  methods { _methods }\n  construct new(attributes, methods) {\n    _attributes = attributes\n    _methods = methods\n  }\n  toString { \"attributes:%(_attributes) methods:%(_methods)\" }\n}\n\x00Argument\x00Function cannot take more than one parameter.\x00Cannot $ an aborted fiber.\x00Fiber has already been called.\x00Cannot call root fiber.\x00Cannot $ a finished fiber.\x00call\x00transfer to\x00try\x00<fn>\x00Size\x00Size cannot be negative.\x00Index\x00Iterator\x00Index 0\x00Index 1\x00Subscript\x00Subscript must be a number or a range.\x00Invalid map iterator.\x00Number literal is too large.\x00Right operand\x00Right hand side of range\x00x value\x00Other value\x00Min value\x00Max value\x00Power value\x00Right operand must be a class.\x00instance of @\x00@$@\x00Code point\x00Code point cannot be negative.\x00Code point cannot be greater than 0x10ffff.\x00Byte\x00Byte cannot be negative.\x00Byte cannot be greater than 0xff.\x00Start\x00@@\x00==(_)\x00!=(_)\x00is(_)\x00toString\x00type\x00Class\x00name\x00supertype\x00attributes\x00Object metaclass\x00same(_,_)\x00Bool\x00Fiber\x00new(_)\x00abort(_)\x00current\x00suspend()\x00yield()\x00yield(_)\x00call()\x00call(_)\x00error\x00isDone\x00transfer()\x00transfer(_)\x00transferError(_)\x00try()\x00try(_)\x00Fn\x00arity\x00call(_,_)\x00call(_,_,_)\x00call(_,_,_,_)\x00call(_,_,_,_,_)\x00call(_,_,_,_,_,_)\x00call(_,_,_,_,_,_,_)\x00call(_,_,_,_,_,_,_,_)\x00call(_,_,_,_,_,_,_,_,_)\x00call(_,_,_,_,_,_,_,_,_,_)\x00call(_,_,_,_,_,_,_,_,_,_,_)\x00call(_,_,_,_,_,_,_,_,_,_,_,_)\x00call(_,_,_,_,_,_,_,_,_,_,_,_,_)\x00call(_,_,_,_,_,_,_,_,_,_,_,_,_,_)\x00call(_,_,_,_,_,_,_,_,_,_,_,_,_,_,_)\x00call(_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_)\x00Null\x00Num\x00fromString(_)\x00infinity\x00nan\x00pi\x00tau\x00largest\x00smallest\x00maxSafeInteger\x00minSafeInteger\x00-(_)\x00+(_)\x00*(_)\x00/(_)\x00<(_)\x00>(_)\x00<=(_)\x00>=(_)\x00&(_)\x00|(_)\x00^(_)\x00<<(_)\x00>>(_)\x00abs\x00acos\x00asin\x00atan\x00cbrt\x00ceil\x00cos\x00floor\x00round\x00min(_)\x00max(_)\x00clamp(_,_)\x00sin\x00sqrt\x00tan\x00log\x00log2\x00exp\x00%(_)\x00..(_)\x00...(_)\x00atan(_)\x00pow(_)\x00fraction\x00isInfinity\x00isInteger\x00isNan\x00sign\x00truncate\x00String\x00fromCodePoint(_)\x00fromByte(_)\x00[_]\x00byteAt_(_)\x00byteCount_\x00codePointAt_(_)\x00contains(_)\x00endsWith(_)\x00indexOf(_)\x00indexOf(_,_)\x00iterateByte_(_)\x00startsWith(_)\x00filled(_,_)\x00[_]=(_)\x00add(_)\x00clear()\x00count\x00insert(_,_)\x00removeAt(_)\x00remove(_)\x00swap(_,_)\x00containsKey(_)\x00keyIteratorValue_(_)\x00valueIteratorValue_(_)\x00Range\x00from\x00to\x00min\x00max\x00isInclusive\x00System\x00clock\x00gc()\x00writeString_(_)\x00[error object]\x00[class %s %p]\x00[closure %p]\x00[fiber %p]\x00[fn %p]\x00[foreign %p]\x00[instance %p]\x00[list %p]\x00[map %p]\x00[module %p]\x00[range %p]\x00%s\x00[upvalue %p]\x00[unknown object %d]\x00%.14g\x00NaN\x00%4d:\x00     \x00 %04d  \x00%-16s %5d '\x00CONSTANT\x00'\n\x00NULL\n\x00FALSE\n\x00TRUE\n\x00LOAD_LOCAL_0\n\x00LOAD_LOCAL_1\n\x00LOAD_LOCAL_2\n\x00LOAD_LOCAL_3\n\x00LOAD_LOCAL_4\n\x00LOAD_LOCAL_5\n\x00LOAD_LOCAL_6\n\x00LOAD_LOCAL_7\n\x00LOAD_LOCAL_8\n\x00%-16s %5d\n\x00LOAD_LOCAL\x00STORE_LOCAL\x00LOAD_UPVALUE\x00STORE_UPVALUE\x00%-16s %5d '%s'\n\x00LOAD_MODULE_VAR\x00STORE_MODULE_VAR\x00LOAD_FIELD_THIS\x00STORE_FIELD_THIS\x00LOAD_FIELD\x00STORE_FIELD\x00POP\n\x00CALL_%-11d %5d '%s'\n\x00SUPER_%-10d %5d '%s' %5d\n\x00%-16s %5d to %d\n\x00JUMP\x00LOOP\x00JUMP_IF\x00AND\x00OR\x00CLOSE_UPVALUE\n\x00RETURN\n\x00%-16s %5d \x00CLOSURE\x00 \x00, \x00local\x00upvalue\x00%s %d\x00\n\x00CONSTRUCT\n\x00FOREIGN_CONSTRUCT\n\x00%-16s %5d fields\n\x00CLASS\x00FOREIGN_CLASS\n\x00END_CLASS\n\x00METHOD_INSTANCE\x00METHOD_STATIC\x00END_MODULE\n\x00IMPORT_MODULE\x00IMPORT_VARIABLE\x00END\n\x00UKNOWN! [%d]\n\x00<core>\x00%s: %s\n\x00(fiber %p) \x00 | \x00$ out of bounds.\x00$ must be a function.\x00$ must be a number.\x00$ must be an integer.\x00Key must be a value type.\x00$ must be a string.\x00Range start\x00Range end\x00Range end out of bounds.\x00@ metaclass\x00-infinity\x00meta\x00random\x00Could not find foreign method '@' for class $ in module '$'.\x00@ does not implement '$'.\x00Class '@' cannot inherit from a non-class object.\x00Class '@' cannot inherit from built-in class '@'.\x00Class '@' cannot inherit from foreign class '@'.\x00Foreign class '@' may not inherit from a class with fields.\x00Class '@' may not have more than 255 fields, including inherited ones.\x00<allocate>\x00<finalize>\x00Could not resolve module '@' imported from '@'.\x00Could not load module '@'.\x00Could not compile module '@'.\x00Could not find a variable named '@' in module '@'.\x00Function expects more arguments.\x00Module '@' is not loaded.\x00$\x00class Meta {\n  static getModuleVariables(module) {\n    if (!(module is String)) Fiber.abort(\"Module name must be a string.\")\n    var result = getModuleVariables_(module)\n    if (result != null) return result\n\n    Fiber.abort(\"Could not find a module named '%(module)'.\")\n  }\n\n  static eval(source) {\n    if (!(source is String)) Fiber.abort(\"Source code must be a string.\")\n\n    var closure = compile_(source, false, false)\n    // TODO: Include compile errors.\n    if (closure == null) Fiber.abort(\"Could not compile source code.\")\n\n    closure.call()\n  }\n\n  static compileExpression(source) {\n    if (!(source is String)) Fiber.abort(\"Source code must be a string.\")\n    return compile_(source, true, true)\n  }\n\n  static compile(source) {\n    if (!(source is String)) Fiber.abort(\"Source code must be a string.\")\n    return compile_(source, false, true)\n  }\n\n  foreign static compile_(source, isExpression, printErrors)\n  foreign static getModuleVariables_(module)\n}\n\x00compile_(_,_,_)\x00getModuleVariables_(_)\x00foreign class Random {\n  construct new() {\n    seed_()\n  }\n\n  construct new(seed) {\n    if (seed is Num) {\n      seed_(seed)\n    } else if (seed is Sequence) {\n      if (seed.isEmpty) Fiber.abort(\"Sequence cannot be empty.\")\n\n      // TODO: Empty sequence.\n      var seeds = []\n      for (element in seed) {\n        if (!(element is Num)) Fiber.abort(\"Sequence elements must all be numbers.\")\n\n        seeds.add(element)\n        if (seeds.count == 16) break\n      }\n\n      // Cycle the values to fill in any missing slots.\n      var i = 0\n      while (seeds.count < 16) {\n        seeds.add(seeds[i])\n        i = i + 1\n      }\n\n      seed_(\n          seeds[0], seeds[1], seeds[2], seeds[3],\n          seeds[4], seeds[5], seeds[6], seeds[7],\n          seeds[8], seeds[9], seeds[10], seeds[11],\n          seeds[12], seeds[13], seeds[14], seeds[15])\n    } else {\n      Fiber.abort(\"Seed must be a number or a sequence of numbers.\")\n    }\n  }\n\n  foreign seed_()\n  foreign seed_(seed)\n  foreign seed_(n1, n2, n3, n4, n5, n6, n7, n8, n9, n10, n11, n12, n13, n14, n15, n16)\n\n  foreign float()\n  float(end) { float() * end }\n  float(start, end) { float() * (end - start) + start }\n\n  foreign int()\n  int(end) { (float() * end).floor }\n  int(start, end) { (float() * (end - start)).floor + start }\n\n  sample(list) {\n    if (list.count == 0) Fiber.abort(\"Not enough elements to sample.\")\n    return list[int(list.count)]\n  }\n  sample(list, count) {\n    if (count > list.count) Fiber.abort(\"Not enough elements to sample.\")\n\n    var result = []\n\n    // The algorithm described in \"Programming pearls: a sample of brilliance\".\n    // Use a hash map for sample sizes less than 1/4 of the population size and\n    // an array of booleans for larger samples. This simple heuristic improves\n    // performance for large sample sizes as well as reduces memory usage.\n    if (count * 4 < list.count) {\n      var picked = {}\n      for (i in list.count - count...list.count) {\n        var index = int(i + 1)\n        if (picked.containsKey(index)) index = i\n        picked[index] = true\n        result.add(list[index])\n      }\n    } else {\n      var picked = List.filled(list.count, false)\n      for (i in list.count - count...list.count) {\n        var index = int(i + 1)\n        if (picked[index]) index = i\n        picked[index] = true\n        result.add(list[index])\n      }\n    }\n\n    return result\n  }\n\n  shuffle(list) {\n    if (list.isEmpty) return\n\n    // Fisher-Yates shuffle.\n    for (i in 0...list.count - 1) {\n      var from = int(i, list.count)\n      var temp = list[from]\n      list[from] = list[i]\n      list[i] = temp\n    }\n  }\n}\n\x00seed_()\x00seed_(_)\x00seed_(_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_)\x00float()\x00int()\x00"
