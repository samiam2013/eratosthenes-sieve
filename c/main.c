#include <stdio.h>
#include <string.h>

// int check(**char sieve, string path);

int main() {
    // the length of the array has to be literal, 
    // hence deriving the maximum value rather than setting a variable 
    //  and allocating with it
    int sieve[10] = {0};
    int max = sizeof(sieve)/sizeof(int);
    printf("max sieve value: %d\n", max);

    return 0;
}