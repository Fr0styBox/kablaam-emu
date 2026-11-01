# CPU instruction structure: modes resolve addresses, cycles are bus accesses, dispatch is a switch

Inside `cpu.Step`, each addressing mode is a function that fetches its operand bytes (advancing PC as it goes), applies its index and page-zero wraps, performs its dummy reads, and returns a `uint16` address. Immediate mode returns `PC+1`. Each operation (`lda`, `sta`, ...) takes that address and does its own reads and writes. The indexed modes with a page-cross penalty (absolute,X, absolute,Y, (indirect),Y) are told whether they serve a read or a write: a read does the dummy read only when it crosses a page, while a write (and later read-modify-write) always does it. All CPU bus traffic goes through two unexported methods, `read` and `write`, that count accesses in an unexported scratch field. The cycle count `Step` returns is that count, because the 6502 makes exactly one bus access per cycle. The field is reset to 0 before `Step` returns, on every path, so it is always 0 between Steps. Opcodes are dispatched by a `switch` with one line per opcode: `case 0xA5: c.lda(c.zeroPage())`. We chose this because separating "where the operand is" from "what the operation does" keeps each opcode to one line and each mode in one place. Counting accesses means correct dummy reads give correct cycle counts, with no cycle table to keep in sync by hand.

## Considered Options

- **Modes that return the operand byte**: stores and read-modify-write need an address, so every mode would need a second variant.
- **A cycle table** (base cycles per opcode, plus one on a page cross): the classic approach, but it duplicates what the dummy reads already encode, and the two can drift apart.
- **An exported running `CPU.Cycles` total**: rejected because ADR 0003 gives the running count to the `Console`, which also adds OAM/DMC DMA stall cycles the CPU never sees. A CPU-side total would be a second count that disagrees with the `Console`'s after the first DMA.
- **A per-Step wrapper type** (`type step struct{ *CPU; cycles int }`) holding the counter, with modes and operations as its methods: cleaner, because no scratch value lives in the state struct, but it adds a concept for little gain while the field is always 0 between Steps.
- **An opcode table** (`[256]` entries of mnemonic, mode and operation): deferred, not rejected. While `Step` is the table's only consumer, a one-line-per-case switch is as readable and needs no function values. **Trigger to reopen:** the debugger's disassembler. When it needs mnemonic, mode and operand length per opcode, it becomes the table's second consumer, and converting one-line cases into table entries is mechanical.
- **Decoding the mode from opcode bits** (the `aaabbbcc` pattern): compact, but the 6502's encoding has too many exceptions to read clearly.

## Consequences

- The scratch counter is an unexported field, so it is wiring under ADR 0003's state rule: Save states never carry it, and tests comparing whole `CPU` structs are unaffected because it is 0 between Steps.
- An unknown opcode still returns 0 cycles and leaves the CPU unchanged, even though its opcode fetch was counted.
- The cycle count is only as good as the dummy reads. SingleStepTests checks both the bus access sequence and the count, so a missing dummy read fails twice.
- If the clock loop ever becomes cycle-exact (ADR 0002's upgrade path), `read` and `write` are the single place where per-access timing would hook in.
