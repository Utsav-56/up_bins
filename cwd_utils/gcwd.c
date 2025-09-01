#include <stdio.h>
#include <stdlib.h>
#include "utils.h"

int main() {
    char* cwd = get_cwd();
    if (cwd) {
        printf("%s\n", cwd);
        // copy_to_clipboard(cwd);
        // printf("Copied to clipboard.\n");
        free(cwd);
    } else {
        fprintf(stderr, "Failed to get current working directory.\n");
    }
    return 0;
}
