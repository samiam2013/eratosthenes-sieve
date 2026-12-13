#include <math.h>
#include <stdio.h>
#include <string.h>

// int check(**char sieve, string path);

int main() {
  // the length of the array has to be literal,
  // hence deriving the maximum value rather than setting a variable
  //  and allocating with it
  int sieve[150];
  int max = sizeof(sieve) / sizeof(int);
  for (int i = 0; i < max; i++) {
    sieve[i] = 1;
  }
//   printf("sieve length: %d\n", max);
  int sr = (int)sqrt((double)max);
//   printf("square root: %d\n", sr);

  for (int i = 2; i <= sr; i++) {
    // printf("punching out factors of %d\n", i);
    for (int j = i * 2; j < max; j += i) {
    //   printf("%d is factor\n", j, i);
      sieve[j] = 0;
    }
  }

  for (int i = 0; i < max; i++) {
    // printf("checking %d\n", i);
    if (sieve[i] == 1) {
      printf("%d\n", i);
    }
  }

  return 0;
}