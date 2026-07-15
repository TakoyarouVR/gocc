int main() {
	int a;
	a = 1;
	return a + foo(2, 3);
}

int foo(int x, int y) {
	return x + y;
}