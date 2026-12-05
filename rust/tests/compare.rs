//! The crate side by side with the Go package (ATT-145). The Go's compare test
//! (compare/compare_test.go) writes its cases and answers into `CMP_DIR`; this runs each case
//! through the Rust, prints how many it compared and every difference, and fails on any.
//! With no `CMP_DIR` it returns at once, so `cargo test` passes over it. The README says how
//! to run it.

use serde_json::Value;

#[test]
fn compare_with_go() {
    let Ok(dir) = std::env::var("CMP_DIR") else {
        return;
    };
    let data = std::fs::read(std::path::Path::new(&dir).join("attend.json")).unwrap();
    let cases: Vec<Value> = serde_json::from_slice(&data).unwrap();
    let mut differ = 0;
    for c in &cases {
        let s = |k: &str| c[k].as_str().unwrap().to_string();
        let (id, window, marked) = (s("id"), s("window"), s("marked"));
        let env = |n: &str| {
            if n == "CLAUDE_CODE_SESSION_ATTENDED" {
                marked.clone()
            } else {
                String::new()
            }
        };
        let got = (attend::attended(&id, &window, env), attend::unattended(&id, &window, env));
        let want = (c["attended"].as_bool().unwrap(), c["unattended"].as_bool().unwrap());
        if got != want {
            differ += 1;
            println!("DIFFERS {c}: Rust {got:?}");
        }
    }
    println!("attend: {} cases compared, {differ} differ", cases.len());
    assert!(!cases.is_empty(), "no cases in {dir}");
    assert_eq!(differ, 0);
}
