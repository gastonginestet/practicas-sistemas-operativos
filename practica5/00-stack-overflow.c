#include <stdio.h>
#include <stdint.h>
#include <string.h>

void privileged_fn() {
    puts("Now you know the secret");
}

/**
 * @brief This function is vulnerable to stack overflow
 * @return 1 if the password is correct, 0 otherwise
 */
int login() {
    int8_t access = 0;
    char password[16];
    printf("access pointer: %p, password pointer: %p, distance: %lu\n",
           &access, password, (char *) &access - password);
    printf("Write password: ");
    gets(password);             // Vulnerable function reads without bounds
    if (strcmp(password, "big secret") == 0) {
        access = 1;
    }
    return access;
}

int main() {
    if (login()) {
        privileged_fn();
    } else {
        printf("Access denied\n");
    }
}
