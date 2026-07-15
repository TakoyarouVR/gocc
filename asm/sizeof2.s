.intel_syntax noprefix
.globl main
main:
  push rbp
  mov rbp, rsp
  sub rsp, 12
  push 8
  pop rax
  mov rsp, rbp
  pop rbp
  ret
