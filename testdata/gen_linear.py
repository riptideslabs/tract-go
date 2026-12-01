"""Writes linear.onnx: y = x @ W + b for x of shape [N, 3], with a symbolic N.

pip install onnx, then python testdata/gen_linear.py from the repo root.
"""
import onnx
from onnx import TensorProto, helper

W = [1.0, 2.0, 3.0, 4.0, 5.0, 6.0]  # 3x2, row-major
B = [0.5, -0.5]

graph = helper.make_graph(
    [helper.make_node('MatMul', ['x', 'W'], ['xw']), helper.make_node('Add', ['xw', 'b'], ['y'])],
    'linear',
    [helper.make_tensor_value_info('x', TensorProto.FLOAT, ['N', 3])],
    [helper.make_tensor_value_info('y', TensorProto.FLOAT, ['N', 2])],
    [helper.make_tensor('W', TensorProto.FLOAT, [3, 2], W), helper.make_tensor('b', TensorProto.FLOAT, [2], B)],
)
model = helper.make_model(graph, opset_imports=[helper.make_opsetid('', 13)], producer_name='tract-go')
model.ir_version = 8
onnx.checker.check_model(model)
onnx.save(model, 'testdata/linear.onnx')
