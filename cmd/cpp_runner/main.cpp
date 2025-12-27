#include "fixup.h"
#include "itm_source.cpp"

extern "C" double atof(const char*);
extern "C" int atoi(const char*);
extern "C" char* strtok(char*, const char*);

int main() {
    FILE* infile = fopen("test_cases.csv", "r");
    FILE* outfile = fopen("results_cpp.csv", "w");
    char line[10000];

    if (!infile) {
        printf("Could not open test_cases.csv\n");
        return 1;
    }

    // Read header
    fgets(line, sizeof(line), infile);
    fprintf(outfile, "id,dbLoss,errNum\n");

    int count = 0;
    while (fgets(line, sizeof(line), infile)) {
        char* row[200];
        int col = 0;
        char* token = strtok(line, ",");
        while (token && col < 200) {
            row[col++] = token;
            token = strtok(NULL, ",");
        }

        if (col < 14) continue;

        const char* id = row[0];
        double tht_m = atof(row[1]);
        double rht_m = atof(row[2]);
        double eps = atof(row[3]);
        double sgm = atof(row[4]);
        double eno = atof(row[5]);
        double freq = atof(row[6]);
        int climate = atoi(row[7]);
        int pol = atoi(row[8]);
        double conf = atof(row[9]);
        double rel = atof(row[10]);
        int np = atoi(row[12]);
        double step = atof(row[13]);

        double elev[200];
        elev[0] = (double)np;
        elev[1] = step;
        for (int i = 0; i <= np; i++) {
            elev[i+2] = atof(row[14 + i]);
        }

        double dbLoss;
        char strmode[100];
        int errNum;

        point_to_point(elev, tht_m, rht_m, eps, sgm, eno, freq, climate, pol, conf, rel, dbLoss, strmode, errNum);

        fprintf(outfile, "%s,%.10f,%d\n", id, dbLoss, errNum);
        count++;
        if (count % 500 == 0) printf("Processed %d cases in C++...\n", count);
    }

    printf("C++ Processing complete. %d cases processed.\n", count);
    fclose(infile);
    fclose(outfile);
    return 0;
}
