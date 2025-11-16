#include <stdio.h>
#include <stdlib.h>

void alloc4(int **addr, int a, int b, int c, int d)
{
    int *heap = *addr;
    heap = (int*)malloc(sizeof(int) * 4);
    heap[0] = a;
    heap[1] = b;
    heap[2] = c;
    heap[3] = d;
}