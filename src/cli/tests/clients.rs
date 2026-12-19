use std::io::{Read, Write};
use std::net::TcpListener;
use std::sync::{Arc, Mutex};
use std::thread;

use qtcloud_auth_cli::client::{Client, CreateClientRequest};

fn start_mock(responses: Vec<String>, seen: Arc<Mutex<Vec<String>>>) -> String {
    let listener = TcpListener::bind("127.0.0.1:0").unwrap();
    let addr = listener.local_addr().unwrap();
    thread::spawn(move || {
        for body in responses {
            let Ok((mut stream, _)) = listener.accept() else {
                break;
            };
            let mut data = Vec::new();
            let mut buf = [0u8; 4096];
            loop {
                let n = stream.read(&mut buf).unwrap_or(0);
                if n == 0 {
                    break;
                }
                data.extend_from_slice(&buf[..n]);
                let text = String::from_utf8_lossy(&data);
                if let Some(head_end) = text.find("\r\n\r\n") {
                    let content_length = text
                        .lines()
                        .find_map(|line| {
                            line.to_ascii_lowercase()
                                .strip_prefix("content-length:")
                                .and_then(|v| v.trim().parse::<usize>().ok())
                        })
                        .unwrap_or(0);
                    if data.len() >= head_end + 4 + content_length {
                        break;
                    }
                }
            }
            let req = String::from_utf8_lossy(&data).to_string();
            seen.lock().unwrap().push(req);
            let resp = format!(
                "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}",
                body.len(),
                body
            );
            let _ = stream.write_all(resp.as_bytes());
        }
    });
    format!("http://{addr}")
}

#[test]
fn lists_and_creates_service_accounts_with_pat() {
    let seen = Arc::new(Mutex::new(Vec::new()));
    let list_body = r#"{"clients":[{"client_id":"qtc_1","name":"pay","grant_types":["client_credentials"],"scopes":["pay:provider"],"audiences":["qtcloud-pay"],"public":false,"disabled":false,"created_at":"2026-12-19T00:00:00Z"}]}"#;
    let create_body = r#"{"client_id":"qtc_2","name":"new","grant_types":["client_credentials"],"scopes":["pay:provider"],"audiences":["qtcloud-pay"],"public":false,"created_at":"2026-12-19T00:00:00Z","client_secret":"secret-once"}"#;
    let base = start_mock(
        vec![list_body.to_string(), create_body.to_string()],
        seen.clone(),
    );
    let client = Client::new(&base);
    let clients = client.list_clients("qtpat_test").unwrap();
    assert_eq!(clients.len(), 1);
    assert_eq!(clients[0].client_id, "qtc_1");

    let created = client
        .create_client(
            "qtpat_test",
            &CreateClientRequest {
                name: "new".into(),
                grant_types: vec!["client_credentials".into()],
                scopes: vec!["pay:provider".into()],
                audiences: vec!["qtcloud-pay".into()],
                public: false,
                redirect_uris: vec![],
            },
        )
        .unwrap();
    assert_eq!(created.client.client_id, "qtc_2");
    assert_eq!(created.client_secret, "secret-once");

    let seen = seen.lock().unwrap();
    assert_eq!(seen.len(), 2);
    assert!(seen[0].starts_with("GET /admin/clients"));
    assert!(seen[0].contains("Bearer qtpat_test"));
    assert!(seen[1].starts_with("POST /admin/clients"));
    assert!(seen[1].contains("\"grant_types\":[\"client_credentials\"]"));
    assert!(seen[1].contains("\"audiences\":[\"qtcloud-pay\"]"));
}
