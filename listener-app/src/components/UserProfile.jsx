import { useState, useEffect } from "react";
import {
  Container,
  Row,
  Col,
  Form,
  Button,
  Alert,
  Card,
} from "react-bootstrap";
import { userService } from "../services/userService";
import Header from "./Header";

const UserProfile = () => {
  const [userData, setUserData] = useState(null);
  const [isEditing, setIsEditing] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const [formData, setFormData] = useState({
    name: "",
    email: "",
  });

  useEffect(() => {
    fetchUserData();
  }, []);

  const fetchUserData = async () => {
    try {
      const data = await userService.getUserDetails();
      setUserData(data);
      setFormData({
        name: data.name,
        email: data.email,
      });
    } catch (err) {
      setError("Failed to fetch user details");
    }
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError("");
    setSuccess("");

    try {
      await userService.updateUserDetails(formData);
      setSuccess("Profile updated successfully");
      setIsEditing(false);
      fetchUserData();
    } catch (err) {
      setError("Failed to update profile");
    }
  };

  if (!userData) {
    return (
      <>
        <Container className="py-5">
          <div className="text-center">Loading...</div>
        </Container>
      </>
    );
  }

  return (
    <>
      <Container className="py-5">
        <Row className="justify-content-center">
          <Col md={8} lg={6}>
            <Card className="shadow-lg border-0">
              <Card.Body className="p-5">
                <h2 className="text-center mb-4">User Profile</h2>

                {error && (
                  <Alert variant="danger" className="mb-4">
                    {error}
                  </Alert>
                )}

                {success && (
                  <Alert variant="success" className="mb-4">
                    {success}
                  </Alert>
                )}

                {!isEditing ? (
                  <div>
                    <div className="mb-4">
                      <h5 className="text-muted mb-2">Name</h5>
                      <p className="fs-5">{userData.name}</p>
                    </div>
                    <div className="mb-4">
                      <h5 className="text-muted mb-2">Email</h5>
                      <p className="fs-5">{userData.email}</p>
                    </div>
                    <div className="d-grid">
                      <Button
                        variant="primary"
                        size="lg"
                        onClick={() => setIsEditing(true)}
                      >
                        Edit Profile
                      </Button>
                    </div>
                  </div>
                ) : (
                  <Form onSubmit={handleSubmit}>
                    <Form.Group className="mb-3">
                      <Form.Label>Name</Form.Label>
                      <Form.Control
                        type="text"
                        value={formData.name}
                        onChange={(e) =>
                          setFormData({ ...formData, name: e.target.value })
                        }
                        required
                      />
                    </Form.Group>
                    <Form.Group className="mb-4">
                      <Form.Label>Email</Form.Label>
                      <Form.Control
                        type="email"
                        value={formData.email}
                        onChange={(e) =>
                          setFormData({ ...formData, email: e.target.value })
                        }
                        required
                      />
                    </Form.Group>
                    <div className="d-grid gap-2">
                      <Button variant="primary" type="submit" size="lg">
                        Save Changes
                      </Button>
                      <Button
                        variant="outline-secondary"
                        size="lg"
                        onClick={() => setIsEditing(false)}
                      >
                        Cancel
                      </Button>
                    </div>
                  </Form>
                )}
              </Card.Body>
            </Card>
          </Col>
        </Row>
      </Container>
    </>
  );
};

export default UserProfile;
