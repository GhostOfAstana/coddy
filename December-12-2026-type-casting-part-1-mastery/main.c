#include <stdio.h>

int main() {
    // Напишите здесь свой код
    int smallNumber = 42;
    float mediumNumber = 123.456f;
    double largeNumber;
    largeNumber = smallNumber;
    printf("Small to large: %.1f\n", largeNumber);
    largeNumber = mediumNumber;
    printf("Medium to large: %.1f\n", largeNumber);
    return 0;
}
