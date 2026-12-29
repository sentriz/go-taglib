// TagLib seeks and tells with long, 32 bits wide in wasm32, so a file of 2 GiB
// or more does not open. off_t has 64 bits.
#pragma once
#include <cstdio>
#define fseek fseeko
#define ftell ftello
