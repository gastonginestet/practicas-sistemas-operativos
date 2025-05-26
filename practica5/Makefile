SOURCES = $(wildcard *.c)
ASSEMBLY_SOURCES = $(SOURCES:.c=.s)
PREPROC_FILES = $(SOURCES:.c=.i)
OBJECTS = $(SOURCES:.c=.o)
EXECUTABLES = $(SOURCES:.c=)

# -fno-stack-protector: Disables stack protection, which helps prevent buffer overflows.
# -z execstack: Allows execution of code on the stack, which can lead to code injection attacks.
# -no-pie: Disables position-independent executables, which can help prevent code injection attacks.
# -fcf-protection=none: Disables control flow protection, which helps prevent code injection attacks.
# -fno-asynchronous-unwind-tables: Disables unwind tables, which can help prevent stack corruption attacks.
# -O0: Disables optimizations, which can make it easier to analyze the code and find vulnerabilities.
INSECURE_FLAGS = \
	-fno-stack-protector\
	-z execstack\
	-no-pie\
	-fcf-protection=none\
	-O0


CFLAGS = -save-temps -g $(INSECURE_FLAGS)

all: $(EXECUTABLES)

clean:
	rm -f $(OBJECTS) $(EXECUTABLES) $(ASSEMBLY_SOURCES) $(PREPROC_FILES)
