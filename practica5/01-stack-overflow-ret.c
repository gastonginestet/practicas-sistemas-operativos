#include <stdio.h>
#include <stdint.h>
#include <string.h>
#include <unistd.h>
#include <stdlib.h>

const char *program_name;

char *gets(char *);

void privileged_fn() {
    printf("uid = %d, euid = %d\n", getuid(), geteuid());
    // Set user ID to root, so child processes will run as root
    if (setuid(0) != 0) {
        perror("Failed to set UID to root");
        printf("Don't forget to set the owner and the SUID bit on this file:\n");
        printf("\tchown root %s\n", program_name);
        printf("\tchmod u+s %s\n", program_name);
        exit(1);
    }
    printf("You are now root\n");
    execl("/bin/sh", "sh", NULL); // Execute a shell
}

/**
 * @brief This function is vulnerable to stack overflow
 * @return 1 if the password is correct, 0 otherwise
 */
int login() {
    char password[16];
    printf("privileged_fn: %p\n", (void *)privileged_fn);
    printf("Write password: ");
    gets(password);             // Vulnerable function reads without bounds
    if (strcmp(password, "big secret") == 0) {
        privileged_fn();
    }
    return 0;
}

int main(int argc, char *argv[]) {
    program_name = argv[0];
    if (!login()) {
        printf("Access denied\n");
    }
}
