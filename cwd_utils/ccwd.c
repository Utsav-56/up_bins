#include <stdio.h>
#include <stdlib.h>
#include "utils.h"

int main() {
    char* cwd = get_cwd();
    if (cwd) {
        copy_to_clipboard(cwd);
        // printf("%s \nCopied to clipboard.\n", cwd);
        free(cwd);
    } else {
        fprintf(stderr, "Failed to get current working directory.\n");
    }
    return 0;
}
