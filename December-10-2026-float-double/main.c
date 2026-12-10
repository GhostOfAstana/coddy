#include <stdio.h>

int main() {
    // Объявите celsius и fahrenheit, затем выполните здесь преобразование
    float celsius = 25.0f;
    double fahrenheit = (celsius * 9.0/5.0) + 32.0;
    printf("%.1f degrees Celsius is equal to %.1f degrees Fahrenheit\n", celsius, fahrenheit);
    return 0;
}
