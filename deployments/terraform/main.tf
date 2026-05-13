resource "aws_eks_cluster" "ghost_cluster" {
  name     = "ghost-production"
  role_arn = aws_iam_role.eks_role.arn

  vpc_config {
    subnet_ids = [aws_subnet.private_1.id, aws_subnet.private_2.id]
  }
}