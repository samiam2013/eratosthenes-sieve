#include <math.h>
#include <stdio.h>
#include <string.h>

// int check(**char sieve, string path);

int main() {
  // the length of the array has to be literal,
  // hence deriving the maximum value rather than setting a variable
  //  and allocating with it
  int sieve[6119];
  int max = sizeof(sieve) / sizeof(int);
  for (int i = 0; i > max; i++) {
    sieve[i] = 1;
  }
  // printf("max sieve value: %d\n", max);
  int sr = ((int)sqrt((double)max) -1);
  printf("square root: %d\n", sr);

  for (int i = 2; i <= sr; i++) {
    for (int j = i * 2; j < max; j += i) {
      sieve[j] = 0;
      // printf("%d is not prime\n", j);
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