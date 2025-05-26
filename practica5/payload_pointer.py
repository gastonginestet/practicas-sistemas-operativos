import argparse
from string import ascii_letters, digits
from itertools import cycle
import sys

def parse_arguments():
    parser = argparse.ArgumentParser(description="Process some integers.")
    parser.add_argument(
        "--padding",
        type=int,
        required=True,
        help="Padding value to be used in the payload pointer.",
    )
    parser.add_argument(
        "--pointer",
        type=str,
        required=True,
        help="Pointer value to be used in the payload pointer.",
    )
    parser.add_argument(
        "--pointer-size",
        type=int,
        choices=[4, 8],
        default=8,
        help="Size of the pointer in bytes (4 or 8).",
    )
    parser.add_argument(
        "--endianness",
        type=str,
        choices=["little", "big"],
        default="little",
        help="Endianness of the pointer value.",
    )
    return parser.parse_args()

def main():
    args = parse_arguments()
    padding_chars = cycle(digits + ascii_letters)
    
    if args.pointer.lower().startswith("0x"):
        args.pointer = args.pointer[2:]

    pointer = bytes.fromhex(args.pointer)
    if args.endianness == "little":
        # Invert the byte order for little-endian
        pointer = pointer[::-1]

    # Print padding
    for _ in range(args.padding):
        print(next(padding_chars), end='')

    sys.stdout.flush()
    # Print the pointer in raw binary with the specified size
    sys.stdout.buffer.write(pointer.ljust(args.pointer_size, b'\x00'))
    print()  # Ensure a newline at the end

if __name__ == "__main__":
    main()