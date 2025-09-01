#include "utils.h"
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#ifdef _WIN32
#include <windows.h>
#include <direct.h>
#define getcwd _getcwd
#else
#include <unistd.h>
#include <limits.h>
#endif

char* get_cwd() {
    char* buffer = NULL;
#ifdef _WIN32
    buffer = (char*)malloc(FILENAME_MAX);
#else
    buffer = (char*)malloc(PATH_MAX);
#endif
    if (!buffer) return NULL;

    if (getcwd(buffer, FILENAME_MAX) != NULL) {
        return buffer;
    } else {
        free(buffer);
        return NULL;
    }
}

void copy_to_clipboard(const char* text) {
#ifdef _WIN32
    const size_t len = strlen(text) + 1;
    HGLOBAL hMem = GlobalAlloc(GMEM_MOVEABLE, len);
    if (!hMem) return;
    memcpy(GlobalLock(hMem), text, len);
    GlobalUnlock(hMem);
    if (OpenClipboard(NULL)) {
        EmptyClipboard();
        SetClipboardData(CF_TEXT, hMem);
        CloseClipboard();
    }
#elif __APPLE__
    FILE* pipe = popen("pbcopy", "w");
    if (pipe) {
        fputs(text, pipe);
        pclose(pipe);
    }
#elif __linux__
    FILE* pipe = popen("xclip -selection clipboard", "w");
    if (!pipe) pipe = popen("xsel --clipboard --input", "w");
    if (pipe) {
        fputs(text, pipe);
        pclose(pipe);
    }
#endif
}
