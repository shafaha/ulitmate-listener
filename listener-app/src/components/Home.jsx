import { Container, Row, Col, Button } from "react-bootstrap";
import { useNavigate } from "react-router-dom";

const Home = () => {
  const navigate = useNavigate();

  return (
    <div
      className="min-vh-100 d-flex align-items-center"
      style={{
        background: "linear-gradient(135deg, #667eea 0%, #764ba2 100%)",
      }}
    >
      <Container>
        <Row className="justify-content-center text-center">
          <Col md={8} lg={6}>
            <div className="bg-white p-5 rounded-4 shadow-lg">
              <h1 className="display-4 mb-4 text-primary">
                Welcome to Listener
              </h1>
              <p className="lead mb-5 text-muted">
                Your ultimate platform for connecting and sharing experiences.
              </p>
              <div className="d-grid gap-3">
                <Button
                  variant="primary"
                  size="lg"
                  className="py-3"
                  onClick={() => navigate("/login")}
                >
                  Login
                </Button>
                <Button
                  variant="outline-primary"
                  size="lg"
                  className="py-3"
                  onClick={() => navigate("/signup")}
                >
                  Sign Up
                </Button>
              </div>
            </div>
          </Col>
        </Row>
      </Container>
    </div>
  );
};

export default Home;
