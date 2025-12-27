#include <iostream>
#include <iomanip>
#include "../../external/itm-longley-rice-dev/cpp/ITMDLL.cpp"

void test_math() {
    std::cout << "--- Math Primitives ---" << std::endl;
    double values[] = {0.1, 0.5, 0.9, 0.99, 0.01};
    for (double v : values) {
        std::cout << "Qerfi(" << v << ") = " << std::setprecision(15) << qerfi(v) << std::endl;
    }
    double z_values[] = {0.0, 0.5, 1.0, 2.0, -1.0};
    for (double z : z_values) {
        std::cout << "Qerf(" << z << ") = " << std::setprecision(15) << qerf(z) << std::endl;
    }
    double v2_values[] = {1.0, 5.0, 6.0, 10.0};
    for (double v2 : v2_values) {
        std::cout << "Aknfe(" << v2 << ") = " << std::setprecision(15) << aknfe(v2) << std::endl;
    }
}

int main() {
    test_math();
    return 0;
}
