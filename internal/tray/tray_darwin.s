#include "textflag.h"

TEXT msgSend<>(SB),NOSPLIT,$0-0
	JMP	libobjc_msgSend(SB)
GLOBL	·msgSend(SB), RODATA, $8
DATA	·msgSend(SB)/8, $msgSend<>(SB)

TEXT getClass<>(SB),NOSPLIT,$0-0
	JMP	libobjc_getClass(SB)
GLOBL	·getClass(SB), RODATA, $8
DATA	·getClass(SB)/8, $getClass<>(SB)

TEXT registerName<>(SB),NOSPLIT,$0-0
	JMP	libobjc_registerName(SB)
GLOBL	·registerName(SB), RODATA, $8
DATA	·registerName(SB)/8, $registerName<>(SB)

TEXT dlopen<>(SB),NOSPLIT,$0-0
	JMP	libc_dlopen(SB)
GLOBL	·dlopen(SB), RODATA, $8
DATA	·dlopen(SB)/8, $dlopen<>(SB)
