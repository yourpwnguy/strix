package types

const (
	// Magic number validation for ELF
	// We will be fucked up if we try it in Big-endian OS
	ELF_MAGIC Elf64_Word = 0x464c457f

	// ELF Class (ei_class)
	ELFCLASSNONE uint8 = 0
	ELFCLASS32   uint8 = 1
	ELFCLASS64   uint8 = 2

	// Data encoding (ei_data)
	ELFDATANONE uint8 = 0
	ELFDATA2LSB uint8 = 1
	ELFDATA2MSB uint8 = 2

	// Object file version (ei_version)
	EV_CURRENT uint8 = 1

	// OS/ABI (ei_osabi)
	ELFOSABI_NONE       uint8 = 0
	ELFOSABI_HPUX       uint8 = 1
	ELFOSABI_NETBSD     uint8 = 2
	ELFOSABI_LINUX      uint8 = 3
	ELFOSABI_SOLARIS    uint8 = 6
	ELFOSABI_AIX        uint8 = 7
	ELFOSABI_IRIX       uint8 = 8
	ELFOSABI_FREEBSD    uint8 = 9
	ELFOSABI_TRU64      uint8 = 10
	ELFOSABI_MODESTO    uint8 = 11
	ELFOSABI_OPENBSD    uint8 = 12
	ELFOSABI_STANDALONE uint8 = 255

	// Legal Values for e_type (Object file type)
	ET_NONE   uint16 = 0
	ET_REL    uint16 = 1
	ET_EXEC   uint16 = 2
	ET_DYN    uint16 = 3
	ET_CORE   uint16 = 4
	ET_LOOS   uint16 = 0xfe00
	ET_HIOS   uint16 = 0xfeff
	ET_LOPROC uint16 = 0xff00
	ET_HIPROC uint16 = 0xffff

	// Legal Values for e_machine (architecture)
	EM_NONE        = 0  /* No machine */
	EM_M32         = 1  /* AT&T WE 32100 */
	EM_SPARC       = 2  /* SUN SPARC */
	EM_386         = 3  /* Intel 80386 */
	EM_68K         = 4  /* Motorola m68k family */
	EM_88K         = 5  /* Motorola m88k family */
	EM_IAMCU       = 6  /* Intel MCU */
	EM_860         = 7  /* Intel 80860 */
	EM_MIPS        = 8  /* MIPS R3000 big-endian */
	EM_S370        = 9  /* IBM System/370 */
	EM_MIPS_RS3_LE = 10 /* MIPS R3000 little-endian */
	/* reserved 11-14 */
	EM_PARISC = 15 /* HPPA */
	/* reserved 16 */
	EM_VPP500      = 17 /* Fujitsu VPP500 */
	EM_SPARC32PLUS = 18 /* Sun's "v8plus" */
	EM_960         = 19 /* Intel 80960 */
	EM_PPC         = 20 /* PowerPC */
	EM_PPC64       = 21 /* PowerPC 64-bit */
	EM_S390        = 22 /* IBM S390 */
	EM_SPU         = 23 /* IBM SPU/SPC */
	/* reserved 24-35 */
	EM_V800         = 36  /* NEC V800 series */
	EM_FR20         = 37  /* Fujitsu FR20 */
	EM_RH32         = 38  /* TRW RH-32 */
	EM_RCE          = 39  /* Motorola RCE */
	EM_ARM          = 40  /* ARM */
	EM_FAKE_ALPHA   = 41  /* Digital Alpha */
	EM_SH           = 42  /* Hitachi SH */
	EM_SPARCV9      = 43  /* SPARC v9 64-bit */
	EM_TRICORE      = 44  /* Siemens Tricore */
	EM_ARC          = 45  /* Argonaut RISC Core */
	EM_H8_300       = 46  /* Hitachi H8/300 */
	EM_H8_300H      = 47  /* Hitachi H8/300H */
	EM_H8S          = 48  /* Hitachi H8S */
	EM_H8_500       = 49  /* Hitachi H8/500 */
	EM_IA_64        = 50  /* Intel Merced */
	EM_MIPS_X       = 51  /* Stanford MIPS-X */
	EM_COLDFIRE     = 52  /* Motorola Coldfire */
	EM_68HC12       = 53  /* Motorola M68HC12 */
	EM_MMA          = 54  /* Fujitsu MMA Multimedia Accelerator */
	EM_PCP          = 55  /* Siemens PCP */
	EM_NCPU         = 56  /* Sony nCPU embedded RISC */
	EM_NDR1         = 57  /* Denso NDR1 microprocessor */
	EM_STARCORE     = 58  /* Motorola Start*Core processor */
	EM_ME16         = 59  /* Toyota ME16 processor */
	EM_ST100        = 60  /* STMicroelectronic ST100 processor */
	EM_TINYJ        = 61  /* Advanced Logic Corp. Tinyj emb.fam */
	EM_X86_64       = 62  /* AMD x86-64 architecture */
	EM_PDSP         = 63  /* Sony DSP Processor */
	EM_PDP10        = 64  /* Digital PDP-10 */
	EM_PDP11        = 65  /* Digital PDP-11 */
	EM_FX66         = 66  /* Siemens FX66 microcontroller */
	EM_ST9PLUS      = 67  /* STMicroelectronics ST9+ 8/16 mc */
	EM_ST7          = 68  /* STmicroelectronics ST7 8 bit mc */
	EM_68HC16       = 69  /* Motorola MC68HC16 microcontroller */
	EM_68HC11       = 70  /* Motorola MC68HC11 microcontroller */
	EM_68HC08       = 71  /* Motorola MC68HC08 microcontroller */
	EM_68HC05       = 72  /* Motorola MC68HC05 microcontroller */
	EM_SVX          = 73  /* Silicon Graphics SVx */
	EM_ST19         = 74  /* STMicroelectronics ST19 8 bit mc */
	EM_VAX          = 75  /* Digital VAX */
	EM_CRIS         = 76  /* Axis Communications 32-bit emb.proc */
	EM_JAVELIN      = 77  /* Infineon Technologies 32-bit emb.proc */
	EM_FIREPATH     = 78  /* Element 14 64-bit DSP Processor */
	EM_ZSP          = 79  /* LSI Logic 16-bit DSP Processor */
	EM_MMIX         = 80  /* Donald Knuth's educational 64-bit proc */
	EM_HUANY        = 81  /* Harvard University machine-independent object files */
	EM_PRISM        = 82  /* SiTera Prism */
	EM_AVR          = 83  /* Atmel AVR 8-bit microcontroller */
	EM_FR30         = 84  /* Fujitsu FR30 */
	EM_D10V         = 85  /* Mitsubishi D10V */
	EM_D30V         = 86  /* Mitsubishi D30V */
	EM_V850         = 87  /* NEC v850 */
	EM_M32R         = 88  /* Mitsubishi M32R */
	EM_MN10300      = 89  /* Matsushita MN10300 */
	EM_MN10200      = 90  /* Matsushita MN10200 */
	EM_PJ           = 91  /* picoJava */
	EM_OPENRISC     = 92  /* OpenRISC 32-bit embedded processor */
	EM_ARC_COMPACT  = 93  /* ARC International ARCompact */
	EM_XTENSA       = 94  /* Tensilica Xtensa Architecture */
	EM_VIDEOCORE    = 95  /* Alphamosaic VideoCore */
	EM_TMM_GPP      = 96  /* Thompson Multimedia General Purpose Proc */
	EM_NS32K        = 97  /* National Semi. 32000 */
	EM_TPC          = 98  /* Tenor Network TPC */
	EM_SNP1K        = 99  /* Trebia SNP 1000 */
	EM_ST200        = 100 /* STMicroelectronics ST200 */
	EM_IP2K         = 101 /* Ubicom IP2xxx */
	EM_MAX          = 102 /* MAX processor */
	EM_CR           = 103 /* National Semi. CompactRISC */
	EM_F2MC16       = 104 /* Fujitsu F2MC16 */
	EM_MSP430       = 105 /* Texas Instruments msp430 */
	EM_BLACKFIN     = 106 /* Analog Devices Blackfin DSP */
	EM_SE_C33       = 107 /* Seiko Epson S1C33 family */
	EM_SEP          = 108 /* Sharp embedded microprocessor */
	EM_ARCA         = 109 /* Arca RISC */
	EM_UNICORE      = 110 /* PKU-Unity & MPRC Peking Uni. mc series */
	EM_EXCESS       = 111 /* eXcess configurable cpu */
	EM_DXP          = 112 /* Icera Semi. Deep Execution Processor */
	EM_ALTERA_NIOS2 = 113 /* Altera Nios II */
	EM_CRX          = 114 /* National Semi. CompactRISC CRX */
	EM_XGATE        = 115 /* Motorola XGATE */
	EM_C166         = 116 /* Infineon C16x/XC16x */
	EM_M16C         = 117 /* Renesas M16C */
	EM_DSPIC30F     = 118 /* Microchip Technology dsPIC30F */
	EM_CE           = 119 /* Freescale Communication Engine RISC */
	EM_M32C         = 120 /* Renesas M32C */
	/* reserved 121-130 */
	EM_TSK3000       = 131 /* Altium TSK3000 */
	EM_RS08          = 132 /* Freescale RS08 */
	EM_SHARC         = 133 /* Analog Devices SHARC family */
	EM_ECOG2         = 134 /* Cyan Technology eCOG2 */
	EM_SCORE7        = 135 /* Sunplus S+core7 RISC */
	EM_DSP24         = 136 /* New Japan Radio (NJR) 24-bit DSP */
	EM_VIDEOCORE3    = 137 /* Broadcom VideoCore III */
	EM_LATTICEMICO32 = 138 /* RISC for Lattice FPGA */
	EM_SE_C17        = 139 /* Seiko Epson C17 */
	EM_TI_C6000      = 140 /* Texas Instruments TMS320C6000 DSP */
	EM_TI_C2000      = 141 /* Texas Instruments TMS320C2000 DSP */
	EM_TI_C5500      = 142 /* Texas Instruments TMS320C55x DSP */
	EM_TI_ARP32      = 143 /* Texas Instruments App. Specific RISC */
	EM_TI_PRU        = 144 /* Texas Instruments Prog. Realtime Unit */
	/* reserved 145-159 */
	EM_MMDSP_PLUS  = 160 /* STMicroelectronics 64bit VLIW DSP */
	EM_CYPRESS_M8C = 161 /* Cypress M8C */
	EM_R32C        = 162 /* Renesas R32C */
	EM_TRIMEDIA    = 163 /* NXP Semi. TriMedia */
	EM_QDSP6       = 164 /* QUALCOMM DSP6 */
	EM_8051        = 165 /* Intel 8051 and variants */
	EM_STXP7X      = 166 /* STMicroelectronics STxP7x */
	EM_NDS32       = 167 /* Andes Tech. compact code emb. RISC */
	EM_ECOG1X      = 168 /* Cyan Technology eCOG1X */
	EM_MAXQ30      = 169 /* Dallas Semi. MAXQ30 mc */
	EM_XIMO16      = 170 /* New Japan Radio (NJR) 16-bit DSP */
	EM_MANIK       = 171 /* M2000 Reconfigurable RISC */
	EM_CRAYNV2     = 172 /* Cray NV2 vector architecture */
	EM_RX          = 173 /* Renesas RX */
	EM_METAG       = 174 /* Imagination Tech. META */
	EM_MCST_ELBRUS = 175 /* MCST Elbrus */
	EM_ECOG16      = 176 /* Cyan Technology eCOG16 */
	EM_CR16        = 177 /* National Semi. CompactRISC CR16 */
	EM_ETPU        = 178 /* Freescale Extended Time Processing Unit */
	EM_SLE9X       = 179 /* Infineon Tech. SLE9X */
	EM_L10M        = 180 /* Intel L10M */
	EM_K10M        = 181 /* Intel K10M */
	/* reserved 182 */
	EM_AARCH64 = 183 /* ARM AARCH64 */
	/* reserved 184 */
	EM_AVR32       = 185 /* Amtel 32-bit microprocessor */
	EM_STM8        = 186 /* STMicroelectronics STM8 */
	EM_TILE64      = 187 /* Tilera TILE64 */
	EM_TILEPRO     = 188 /* Tilera TILEPro */
	EM_MICROBLAZE  = 189 /* Xilinx MicroBlaze */
	EM_CUDA        = 190 /* NVIDIA CUDA */
	EM_TILEGX      = 191 /* Tilera TILE-Gx */
	EM_CLOUDSHIELD = 192 /* CloudShield */
	EM_COREA_1ST   = 193 /* KIPO-KAIST Core-A 1st gen. */
	EM_COREA_2ND   = 194 /* KIPO-KAIST Core-A 2nd gen. */
	EM_ARCV2       = 195 /* Synopsys ARCv2 ISA.  */
	EM_OPEN8       = 196 /* Open8 RISC */
	EM_RL78        = 197 /* Renesas RL78 */
	EM_VIDEOCORE5  = 198 /* Broadcom VideoCore V */
	EM_78KOR       = 199 /* Renesas 78KOR */
	EM_56800EX     = 200 /* Freescale 56800EX DSC */
	EM_BA1         = 201 /* Beyond BA1 */
	EM_BA2         = 202 /* Beyond BA2 */
	EM_XCORE       = 203 /* XMOS xCORE */
	EM_MCHP_PIC    = 204 /* Microchip 8-bit PIC(r) */
	EM_INTELGT     = 205 /* Intel Graphics Technology */
	/* reserved 206-209 */
	EM_KM32        = 210 /* KM211 KM32 */
	EM_KMX32       = 211 /* KM211 KMX32 */
	EM_EMX16       = 212 /* KM211 KMX16 */
	EM_EMX8        = 213 /* KM211 KMX8 */
	EM_KVARC       = 214 /* KM211 KVARC */
	EM_CDP         = 215 /* Paneve CDP */
	EM_COGE        = 216 /* Cognitive Smart Memory Processor */
	EM_COOL        = 217 /* Bluechip CoolEngine */
	EM_NORC        = 218 /* Nanoradio Optimized RISC */
	EM_CSR_KALIMBA = 219 /* CSR Kalimba */
	EM_Z80         = 220 /* Zilog Z80 */
	EM_VISIUM      = 221 /* Controls and Data Services VISIUMcore */
	EM_FT32        = 222 /* FTDI Chip FT32 */
	EM_MOXIE       = 223 /* Moxie processor */
	EM_AMDGPU      = 224 /* AMD GPU */
	/* reserved 225-242 */
	EM_RISCV = 243 /* RISC-V */

	EM_BPF       = 247 /* Linux BPF -- in-kernel virtual machine */
	EM_CSKY      = 252 /* C-SKY */
	EM_LOONGARCH = 258 /* LoongArch */

	// Program Header related consts
	// Legal values for p_type (segment type)
	PT_NULL         uint32 = 0          /* Program header table entry unused */
	PT_LOAD         uint32 = 1          /* Loadable program segment */
	PT_DYNAMIC      uint32 = 2          /* Dynamic linking information */
	PT_INTERP       uint32 = 3          /* Program interpreter */
	PT_NOTE         uint32 = 4          /* Auxiliary information */
	PT_SHLIB        uint32 = 5          /* Reserved */
	PT_PHDR         uint32 = 6          /* Entry for header table itself */
	PT_TLS          uint32 = 7          /* Thread-local storage segment */
	PT_NUM          uint32 = 8          /* Number of defined types */
	PT_LOOS         uint32 = 0x60000000 /* Start of OS-specific */
	PT_GNU_EH_FRAME uint32 = 0x6474e550 /* GCC .eh_frame_hdr segment */
	PT_GNU_STACK    uint32 = 0x6474e551 /* Indicates stack executability */
	PT_GNU_RELRO    uint32 = 0x6474e552 /* Read-only after relocation */
	PT_GNU_PROPERTY uint32 = 0x6474e553 /* GNU property */
	PT_GNU_SFRAME   uint32 = 0x6474e554 /* SFrame segment.  */
	PT_LOSUNW       uint32 = 0x6ffffffa
	PT_SUNWBSS      uint32 = 0x6ffffffa /* Sun Specific segment */
	PT_SUNWSTACK    uint32 = 0x6ffffffb /* Stack segment */
	PT_HISUNW       uint32 = 0x6fffffff
	PT_HIOS         uint32 = 0x6fffffff /* End of OS-specific */
	PT_LOPROC       uint32 = 0x70000000 /* Start of processor-specific */
	PT_HIPROC       uint32 = 0x7fffffff /* End of processor-specific */

	// Legal values for p_flags (segment flags)
	PF_X uint32 = 1
	PF_W uint32 = 2
	PF_R uint32 = 4

	///////////////////////////////////////////////////////////////////////////////////////////////////
	////////////////////////////// SECTION HEADERS SPECIFIC ///////////////////////////////////////////
	///////////////////////////////////////////////////////////////////////////////////////////////////

	//	 Legal values for sh_type (section type).
	SHT_NULL           uint32 = 0          /* Section header table entry unused */
	SHT_PROGBITS       uint32 = 1          /* Program data */
	SHT_SYMTAB         uint32 = 2          /* Symbol table */
	SHT_STRTAB         uint32 = 3          /* String table */
	SHT_RELA           uint32 = 4          /* Relocation entries with addends */
	SHT_HASH           uint32 = 5          /* Symbol hash table */
	SHT_DYNAMIC        uint32 = 6          /* Dynamic linking information */
	SHT_NOTE           uint32 = 7          /* Notes */
	SHT_NOBITS         uint32 = 8          /* Program space with no data (bss) */
	SHT_REL            uint32 = 9          /* Relocation entries, no addends */
	SHT_SHLIB          uint32 = 10         /* Reserved */
	SHT_DYNSYM         uint32 = 11         /* Dynamic linker symbol table */
	SHT_INIT_ARRAY     uint32 = 14         /* Array of constructors */
	SHT_FINI_ARRAY     uint32 = 15         /* Array of destructors */
	SHT_PREINIT_ARRAY  uint32 = 16         /* Array of pre-constructors */
	SHT_GROUP          uint32 = 17         /* Section group */
	SHT_SYMTAB_SHNDX   uint32 = 18         /* Extended section indices */
	SHT_RELR           uint32 = 19         /* RELR relative relocations */
	SHT_NUM            uint32 = 20         /* Number of defined types.  */
	SHT_LOOS           uint32 = 0x60000000 /* Start OS-specific.  */
	SHT_GNU_SFRAME     uint32 = 0x6ffffff4 /* GNU SFrame stack trace format.  */
	SHT_GNU_ATTRIBUTES uint32 = 0x6ffffff5 /* Object attributes.  */
	SHT_GNU_HASH       uint32 = 0x6ffffff6 /* GNU-style hash table.  */
	SHT_GNU_LIBLIST    uint32 = 0x6ffffff7 /* Prelink library list */
	SHT_CHECKSUM       uint32 = 0x6ffffff8 /* Checksum for DSO content.  */
	SHT_LOSUNW         uint32 = 0x6ffffffa /* Sun-specific low bound.  */
	SHT_SUNW_move      uint32 = 0x6ffffffa
	SHT_SUNW_COMDAT    uint32 = 0x6ffffffb
	SHT_SUNW_syminfo   uint32 = 0x6ffffffc
	SHT_GNU_verdef     uint32 = 0x6ffffffd /* Version definition section.  */
	SHT_GNU_verneed    uint32 = 0x6ffffffe /* Version needs section.  */
	SHT_GNU_versym     uint32 = 0x6fffffff /* Version symbol table.  */
	SHT_HISUNW         uint32 = 0x6fffffff /* Sun-specific high bound.  */
	SHT_HIOS           uint32 = 0x6fffffff /* End OS-specific type */
	SHT_LOPROC         uint32 = 0x70000000 /* Start of processor-specific */
	SHT_HIPROC         uint32 = 0x7fffffff /* End of processor-specific */
	SHT_LOUSER         uint32 = 0x80000000 /* Start of application-specific */
	SHT_HIUSER         uint32 = 0x8fffffff /* End of application-specific */

	// Special section index values
	SHN_UNDEF  uint16 = 0      /* Undefined section */
	SHN_XINDEX uint16 = 0xffff /* Extended section index */

	// Legal values for sh_flags (section flags). These are Elf64_Xword values
	// in the ELF64 ABI, even though the interesting bits all live in the low
	// 32 bits today.
	SHF_WRITE            uint64 = (1 << 0)   // Writable
	SHF_ALLOC            uint64 = (1 << 1)   // Occupies memory during execution */
	SHF_EXECINSTR        uint64 = (1 << 2)   // Executable
	SHF_MERGE            uint64 = (1 << 4)   // Might be merged
	SHF_STRINGS          uint64 = (1 << 5)   // Contains nul-terminated strings
	SHF_INFO_LINK        uint64 = (1 << 6)   // `sh_info' contains SHT index
	SHF_LINK_ORDER       uint64 = (1 << 7)   // Preserve order after combining
	SHF_OS_NONCONFORMING uint64 = (1 << 8)   // Non-standard OS specific handling required
	SHF_GROUP            uint64 = (1 << 9)   // Section is member of a group.
	SHF_TLS              uint64 = (1 << 10)  // Section hold thread-local data.
	SHF_COMPRESSED       uint64 = (1 << 11)  // Section with compressed data.
	SHF_MASKOS           uint64 = 0x0ff00000 // OS-specific.
	SHF_MASKPROC         uint64 = 0xf0000000 // Processor-specific
	SHF_GNU_RETAIN       uint64 = (1 << 21)  // Not to be GCed by linker.
	SHF_ORDERED          uint64 = (1 << 30)  // Special ordering requirement
	SHF_EXCLUDE          uint64 = (1 << 31)  // Excluded unless referenced or allocated
)
