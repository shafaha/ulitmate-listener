import React, { useState, useEffect } from "react";
import {
  Container,
  Row,
  Col,
  Form,
  Button,
  Card,
  Alert,
  Tabs,
  Tab,
} from "react-bootstrap";
import { requestService } from "../services/requestService";
import ChatContainer from "./ChatContainer";

const UserLanding = () => {
  const [requestType, setRequestType] = useState("general");
  const [formData, setFormData] = useState({
    topic: "",
    creditRate: "",
    problem: "",
    disease: "",
    symptoms: "",
  });
  const [recentRequests, setRecentRequests] = useState([]);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  useEffect(() => {
    // Fetch recent requests
    fetchRecentRequests();
  }, []);

  const fetchRecentRequests = async () => {
    try {
      const requests = await requestService.getRequests();
      setRecentRequests(requests);
    } catch (error) {
      setError("Failed to fetch recent requests");
    }
  };

  const handleInputChange = (e) => {
    const { name, value } = e.target;
    setFormData((prev) => ({
      ...prev,
      [name]: value,
    }));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError("");
    setSuccess("");

    try {
      const requestData = {
        topic: formData.topic,
        creditRate: parseInt(formData.creditRate),
        problem: formData.problem,
        type: requestType,
        status: "new",
        ...(requestType === "medical" && {
          disease: formData.disease,
          symptoms: formData.symptoms,
        }),
      };

      await requestService.createRequest(requestData);
      setSuccess("Request created successfully");
      setFormData({
        topic: "",
        creditRate: "",
        problem: "",
        disease: "",
        symptoms: "",
      });
      fetchRecentRequests();
    } catch (error) {
      setError(error.message);
    }
  };

  return (
    <Container fluid className="py-4">
      <Row>
        {/* Request Form Section */}
        <Col md={6}>
          <Card className="mb-4">
            <Card.Header>
              <Tabs
                activeKey={requestType}
                onSelect={(k) => setRequestType(k)}
                className="mb-3"
              >
                <Tab eventKey="general" title="General Request">
                  <Form onSubmit={handleSubmit}>
                    <Form.Group className="mb-3">
                      <Form.Label>Topic</Form.Label>
                      <Form.Control
                        type="text"
                        name="topic"
                        value={formData.topic}
                        onChange={handleInputChange}
                        required
                      />
                    </Form.Group>

                    <Form.Group className="mb-3">
                      <Form.Label>Credit Rate</Form.Label>
                      <Form.Control
                        type="number"
                        name="creditRate"
                        value={formData.creditRate}
                        onChange={handleInputChange}
                        required
                      />
                    </Form.Group>

                    <Form.Group className="mb-3">
                      <Form.Label>Problem Description</Form.Label>
                      <Form.Control
                        as="textarea"
                        rows={3}
                        name="problem"
                        value={formData.problem}
                        onChange={handleInputChange}
                        required
                      />
                    </Form.Group>

                    <Button type="submit" variant="primary">
                      Submit Request
                    </Button>
                  </Form>
                </Tab>

                <Tab eventKey="medical" title="Medical Request">
                  <Form onSubmit={handleSubmit}>
                    <Form.Group className="mb-3">
                      <Form.Label>Topic</Form.Label>
                      <Form.Control
                        type="text"
                        name="topic"
                        value={formData.topic}
                        onChange={handleInputChange}
                        required
                      />
                    </Form.Group>

                    <Form.Group className="mb-3">
                      <Form.Label>Credit Rate</Form.Label>
                      <Form.Control
                        type="number"
                        name="creditRate"
                        value={formData.creditRate}
                        onChange={handleInputChange}
                        required
                      />
                    </Form.Group>

                    <Form.Group className="mb-3">
                      <Form.Label>Disease</Form.Label>
                      <Form.Control
                        type="text"
                        name="disease"
                        value={formData.disease}
                        onChange={handleInputChange}
                        required
                      />
                    </Form.Group>

                    <Form.Group className="mb-3">
                      <Form.Label>Symptoms</Form.Label>
                      <Form.Control
                        as="textarea"
                        rows={3}
                        name="symptoms"
                        value={formData.symptoms}
                        onChange={handleInputChange}
                        required
                      />
                    </Form.Group>

                    <Form.Group className="mb-3">
                      <Form.Label>Problem Description</Form.Label>
                      <Form.Control
                        as="textarea"
                        rows={3}
                        name="problem"
                        value={formData.problem}
                        onChange={handleInputChange}
                        required
                      />
                    </Form.Group>

                    <Button type="submit" variant="primary">
                      Submit Medical Request
                    </Button>
                  </Form>
                </Tab>
              </Tabs>
            </Card.Header>
          </Card>

          {/* Recent Requests Section */}
          <Card>
            <Card.Header>Recent Requests</Card.Header>
            <Card.Body>
              {recentRequests.length === 0 ? (
                <p>No recent requests</p>
              ) : (
                <div className="list-group">
                  {recentRequests.map((request) => (
                    <div key={request.id} className="list-group-item">
                      <h6>{request.topic}</h6>
                      <p className="mb-1">{request.problem}</p>
                      <small>Status: {request.status}</small>
                    </div>
                  ))}
                </div>
              )}
            </Card.Body>
          </Card>
        </Col>

        {/* Chat Section */}
        <Col
          md={6}
          style={{ height: "100vh", display: "flex", flexDirection: "column" }}
        >
          <div style={{ flex: 1, display: "flex", flexDirection: "column" }}>
            <ChatContainer />
          </div>
        </Col>
      </Row>

      {error && (
        <Alert variant="danger" className="mt-3">
          {error}
        </Alert>
      )}
      {success && (
        <Alert variant="success" className="mt-3">
          {success}
        </Alert>
      )}
    </Container>
  );
};

export default UserLanding;
