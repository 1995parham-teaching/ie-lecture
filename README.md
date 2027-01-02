# ie-lecture

<p align="center">
  <img src=".github/assets/banner.webp" alt="ie-lecture: a panda connects a server to a web page" width="880">
</p>

<p align="center">
  <a href="https://teaching.1995parham.me/ie-lecture/"><img src="https://img.shields.io/badge/course_site-open-22d3ee?style=flat-square" alt="course site"></a>
  <a href="https://github.com/1995parham-teaching/ie-lecture/actions/workflows/github-pages.yml"><img src="https://img.shields.io/github/actions/workflow/status/1995parham-teaching/ie-lecture/github-pages.yml?branch=main&style=flat-square&label=pages" alt="pages"></a>
  <a href="https://github.com/1995parham-teaching/ie-lecture/actions/workflows/format.yml"><img src="https://img.shields.io/github/actions/workflow/status/1995parham-teaching/ie-lecture/format.yml?branch=main&style=flat-square&label=format" alt="format"></a>
  <a href="https://github.com/1995parham-teaching/ie-lecture"><img src="https://img.shields.io/github/stars/1995parham-teaching/ie-lecture?style=flat-square&color=f97316" alt="stars"></a>
</p>

The slides of the **Internet Engineering** course, from the first HTTP request to a back end in a container. They run in the browser, and you can read all of them on the [course site](https://teaching.1995parham.me/ie-lecture/).

- 🌐 **The whole path**: HTTP, HTML, CSS, JavaScript, back-end development, containers and security.
- 🐹 **The back end is in Go**, and the sample code is in [go-lecture](https://github.com/1995parham-teaching/go-lecture).
- ✍️ **Drawings instead of long text**, made for teaching in front of a class.
- 🔄 **Still taught**: the slides were last taught in fall 2026.

> [!NOTE]
> Web technology changes quickly, so a slide can be older than the tool it shows. Corrections are welcome as pull requests.

## 📚 Lectures

| #   | Lecture                                                                                                            | Sessions |
| --- | ------------------------------------------------------------------------------------------------------------------ | -------- |
| 1   | [Introduction](https://teaching.1995parham.me/ie-lecture/lectures/lecture-1/)                                      | 1        |
| 2   | [HTTP](https://teaching.1995parham.me/ie-lecture/lectures/lecture-2/)                                              | 4        |
| 3   | [HTML](https://teaching.1995parham.me/ie-lecture/lectures/lecture-3/)                                              |          |
| 4   | [CSS](https://teaching.1995parham.me/ie-lecture/lectures/lecture-4/)                                               |          |
| 5   | [JavaScript](https://teaching.1995parham.me/ie-lecture/lectures/lecture-5/)                                        |          |
| 6   | [JSON, Thrift and gRPC](https://teaching.1995parham.me/ie-lecture/lectures/lecture-6/)                             |          |
| 7   | [Go Programming](https://teaching.1995parham.me/ie-lecture/lectures/lecture-7/), with an HTTP server on `net/http` | 4        |
| 9   | [Web Application Architectures](https://teaching.1995parham.me/ie-lecture/lectures/lecture-9/)                     |          |
| 10  | [Virtualization](https://teaching.1995parham.me/ie-lecture/lectures/lecture-10/)                                   |          |
| 11  | [Web Security](https://teaching.1995parham.me/ie-lecture/lectures/lecture-11/)                                     | 2        |
| 12  | [AI in Backend Development](https://teaching.1995parham.me/ie-lecture/lectures/lecture-12/)                        | 1        |

Where no number is given, it depends on the term. The sessions of the teaching assistants cover git, an HTTP client, HTML and CSS, JavaScript and React, back-end development, and Docker.

<details>
<summary>Extra decks, not taught in class</summary>

Students wrote several of these as their course presentations.

- [CGI](https://teaching.1995parham.me/ie-lecture/lectures/lecture-8/): how servers answered requests before frameworks existed
- [CORS](https://teaching.1995parham.me/ie-lecture/lectures/cors/), [React](https://teaching.1995parham.me/ie-lecture/lectures/react/), [Vue.js](https://teaching.1995parham.me/ie-lecture/lectures/vuejs/), [Redux](https://teaching.1995parham.me/ie-lecture/lectures/redux/) and [WebAssembly](https://teaching.1995parham.me/ie-lecture/lectures/webassembly/)
- [MongoDB](https://teaching.1995parham.me/ie-lecture/lectures/mongodb/), [NATS](https://teaching.1995parham.me/ie-lecture/lectures/nats101/) and [Cloud Native and Kubernetes](https://teaching.1995parham.me/ie-lecture/lectures/k8s/)
- [Presentations](https://teaching.1995parham.me/ie-lecture/lectures/lecture-42/): the rules for the optional student presentation

</details>

**Before this course** you need Introduction to Programming and Advanced Programming. Take Database Design before it or at the same time.

## 🚀 Run the slides on your computer

You need [Node.js](https://nodejs.org) and the **extended** version of [Hugo](https://gohugo.io/installation/).

1. Get the slides and the packages they use:

   ```bash
   git clone https://github.com/1995parham-teaching/ie-lecture
   cd ie-lecture
   npm install
   ```

2. Start the site, and open the address that Hugo prints:

   ```bash
   hugo server
   ```

Each lecture is one file, `content/lectures/<name>/index.html`. Run `npx prettier --write <file>` after a change, because the workflow checks the format.

## 🎓 Taught at

| University                         | Terms                                                                                        |
| ---------------------------------- | -------------------------------------------------------------------------------------------- |
| Amirkabir University of Technology | Fall 2020, Spring 2021, Fall 2021, Spring 2022, Fall 2022, Fall 2023, Spring 2024, Fall 2026 |
| Shahid Beheshti University         | Fall 2020, Spring 2021, Fall 2021                                                            |

## 🔗 Related

- [ie-assignments](https://github.com/1995parham-teaching/ie-assignments): the assignments of the course
- [fandogh](https://github.com/1995parham-teaching/fandogh) and [students-fall-2023](https://github.com/1995parham-teaching/students-fall-2023): complete back ends in Go to read after lecture 7
- [k1s](https://github.com/1995parham-teaching/k1s): a first program on Kubernetes

## License

[GPL-3.0](LICENSE). The illustration in the banner was made with an image model.
