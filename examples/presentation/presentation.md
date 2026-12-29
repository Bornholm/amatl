---
title: My first slide
---

# {{ .Meta.title }}

Write your Markdown as usual...

---

# Another slide

... with an image ...

![](../../misc/resources/logo.svg)

---

# Third slide

... code highlighting ...

```js
function isOdd(v) {
  return v % 2 !== 1;
}
```

---

# Last slide

... and even diagrams!

```mermaid
graph TD;
    A-->B;
    A-->C;
    B-->D;
    C-->D;
```
