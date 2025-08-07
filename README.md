# PV Model

[中文文档](README_zh.md)

Common models for the 408 Operating System major question in postgraduate entrance exams, implemented in Go language.

## Overview

In the postgraduate entrance examination for computer science in China (known as 408), semaphore PV operations have always been a must-examined major question. Many students lack experience in multithreaded programming or only have experience with well-encapsulated parallel programming implementations (such as process communication provided by Java).

The high support for concurrency in Go language allows us to implement PV operations in a way very close to pseudocode (even to the answers of real exam questions), and even directly run them, which is believed to be helpful for learning and intuitively understanding parallel programming.

The underlying implementation of this project uses pipes to implement semaphores, the code is very simple, and all models are equipped with executable routines through `go test`.

**Note**, under the current implementation, the `go test` routines are permanently executed. We can make the program exit at a scheduled time, but this will increase the complexity of the code. I hope to maintain the simplicity of the PV model code.

## How to Contribute

Currently, only the three most classic models of producer-consumer, writer-reader, and philosopher dining are implemented, and it is hoped that more classic semaphore models and the implementation of past 408 exam questions can be added.

Please implement them in the format of the existing models, and all models need to be equipped with corresponding `go test` routines before they can be merged.
